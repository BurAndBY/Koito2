package oidc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type ProviderConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       string
	HTTPClient   *http.Client
}

type DiscoveryDoc struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JwksURI               string `json:"jwks_uri"`
}

type Client struct {
	cfg        ProviderConfig
	httpClient *http.Client

	mu          sync.RWMutex
	discovery   *DiscoveryDoc
	discoveryAt time.Time
	keys        map[string]any
	singleKey   any
	jwksAt      time.Time
}

func NewClient(cfg ProviderConfig) *Client {
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	if cfg.Scopes == "" {
		cfg.Scopes = "openid profile email"
	}
	return &Client{
		cfg:        cfg,
		httpClient: hc,
		keys:       make(map[string]any),
	}
}

func RandomBase64URL(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (c *Client) getDiscovery(ctx context.Context) (*DiscoveryDoc, error) {
	c.mu.RLock()
	if c.discovery != nil && time.Since(c.discoveryAt) < 15*time.Minute {
		doc := c.discovery
		c.mu.RUnlock()
		return doc, nil
	}
	c.mu.RUnlock()

	wellKnown := strings.TrimRight(c.cfg.Issuer, "/") + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wellKnown, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("discovery fetch failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("discovery returned status %d", resp.StatusCode)
	}
	var doc DiscoveryDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, fmt.Errorf("discovery decode failed: %w", err)
	}
	if doc.Issuer == "" || doc.AuthorizationEndpoint == "" || doc.TokenEndpoint == "" || doc.JwksURI == "" {
		return nil, errors.New("discovery document missing required endpoints")
	}

	c.mu.Lock()
	c.discovery = &doc
	c.discoveryAt = time.Now()
	c.mu.Unlock()
	return &doc, nil
}

func (c *Client) refreshJWKS(ctx context.Context, jwksURI string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURI, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("jwks fetch failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks returned status %d", resp.StatusCode)
	}
	var set JWKS
	if err := json.NewDecoder(resp.Body).Decode(&set); err != nil {
		return fmt.Errorf("jwks decode failed: %w", err)
	}
	keys := make(map[string]any, len(set.Keys))
	var parsed []any
	for _, k := range set.Keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		pub, err := ParseJWKPublicKey(k)
		if err != nil {
			continue
		}
		parsed = append(parsed, pub)
		if k.Kid != "" {
			keys[k.Kid] = pub
		}
	}
	if len(parsed) == 0 {
		return errors.New("jwks contained no usable signing keys")
	}
	c.mu.Lock()
	c.keys = keys
	if len(parsed) == 1 {
		c.singleKey = parsed[0]
	} else {
		c.singleKey = nil
	}
	c.jwksAt = time.Now()
	c.mu.Unlock()
	return nil
}

func (c *Client) lookupKey(ctx context.Context, jwksURI, kid string) (any, error) {
	find := func() any {
		c.mu.RLock()
		defer c.mu.RUnlock()
		if kid != "" {
			return c.keys[kid]
		}
		return c.singleKey
	}
	if k := find(); k != nil {
		return k, nil
	}
	if err := c.refreshJWKS(ctx, jwksURI); err != nil {
		return nil, err
	}
	if k := find(); k != nil {
		return k, nil
	}
	return nil, fmt.Errorf("no matching signing key found for kid %q", kid)
}

func (c *Client) AuthURL(ctx context.Context, state, nonce, codeVerifier string) (string, error) {
	doc, err := c.getDiscovery(ctx)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(doc.AuthorizationEndpoint)
	if err != nil {
		return "", fmt.Errorf("invalid authorization endpoint: %w", err)
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", c.cfg.ClientID)
	q.Set("redirect_uri", c.cfg.RedirectURL)
	q.Set("scope", c.cfg.Scopes)
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", PKCEChallenge(codeVerifier))
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (c *Client) ExchangeAndVerify(ctx context.Context, code, codeVerifier, expectedNonce string) (*IDClaims, error) {
	doc, err := c.getDiscovery(ctx)
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {c.cfg.RedirectURL},
		"client_id":     {c.cfg.ClientID},
		"code_verifier": {codeVerifier},
	}
	if c.cfg.ClientSecret != "" {
		form.Set("client_secret", c.cfg.ClientSecret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, doc.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint returned status %d", resp.StatusCode)
	}
	var tokResp struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokResp); err != nil {
		return nil, fmt.Errorf("token response decode failed: %w", err)
	}
	if tokResp.Error != "" {
		return nil, fmt.Errorf("token endpoint error: %s", tokResp.Error)
	}
	if tokResp.IDToken == "" {
		return nil, errors.New("token response missing id_token")
	}

	claims, err := VerifyIDToken(
		tokResp.IDToken,
		func(kid string) (any, error) { return c.lookupKey(ctx, doc.JwksURI, kid) },
		doc.Issuer,
		c.cfg.ClientID,
		expectedNonce,
		time.Now(),
	)
	if err != nil {
		return nil, err
	}

	if (claims.PreferredUsername == "" || claims.Email == "" || claims.Name == "") &&
		doc.UserinfoEndpoint != "" && tokResp.AccessToken != "" {
		c.enrichFromUserinfo(ctx, doc.UserinfoEndpoint, tokResp.AccessToken, claims)
	}
	return claims, nil
}

func (c *Client) enrichFromUserinfo(ctx context.Context, endpoint, accessToken string, claims *IDClaims) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.httpClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	defer resp.Body.Close()
	var ui struct {
		Sub               string `json:"sub"`
		Email             string `json:"email"`
		Name              string `json:"name"`
		PreferredUsername string `json:"preferred_username"`
	}
	if json.NewDecoder(resp.Body).Decode(&ui) != nil || ui.Sub != claims.Subject {
		return
	}
	if claims.PreferredUsername == "" {
		claims.PreferredUsername = ui.PreferredUsername
	}
	if claims.Email == "" {
		claims.Email = ui.Email
	}
	if claims.Name == "" {
		claims.Name = ui.Name
	}
}
