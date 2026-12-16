package oidc_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gabehf/koito/internal/oidc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func signRS256JWT(t *testing.T, priv *rsa.PrivateKey, header map[string]any, payload map[string]any) string {
	t.Helper()
	hb, err := json.Marshal(header)
	require.NoError(t, err)
	pb, err := json.Marshal(payload)
	require.NoError(t, err)
	hEnc := base64.RawURLEncoding.EncodeToString(hb)
	pEnc := base64.RawURLEncoding.EncodeToString(pb)
	input := hEnc + "." + pEnc
	sum := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	require.NoError(t, err)
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestOIDCClientPKCEAndJWTVerification(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	var srvURL string
	var issuedNonce string
	var nextIDToken string

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(oidc.DiscoveryDoc{
			Issuer:                srvURL,
			AuthorizationEndpoint: srvURL + "/authorize",
			TokenEndpoint:         srvURL + "/token",
			UserinfoEndpoint:      srvURL + "/userinfo",
			JwksURI:               srvURL + "/jwks.json",
		})
	})
	mux.HandleFunc("/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		eBytes := big.NewInt(int64(priv.PublicKey.E)).Bytes()
		_ = json.NewEncoder(w).Encode(oidc.JWKS{
			Keys: []oidc.JWK{{
				Kty: "RSA",
				Kid: "key-1",
				Use: "sig",
				Alg: "RS256",
				N:   base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes()),
				E:   base64.RawURLEncoding.EncodeToString(eBytes),
			}},
		})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		if nextIDToken != "" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "acc-1", "id_token": nextIDToken})
			return
		}
		tok := signRS256JWT(t, priv,
			map[string]any{"alg": "RS256", "kid": "key-1", "typ": "JWT"},
			map[string]any{
				"iss":                srvURL,
				"sub":                "sub-123",
				"aud":                "koito-client",
				"exp":                time.Now().Add(10 * time.Minute).Unix(),
				"iat":                time.Now().Unix(),
				"nonce":              issuedNonce,
				"preferred_username": "alice",
				"email":              "alice@example.com",
				"name":               "Alice Example",
			},
		)
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "acc-1", "id_token": tok})
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	client := oidc.NewClient(oidc.ProviderConfig{
		Issuer:       srvURL,
		ClientID:     "koito-client",
		ClientSecret: "secret",
		RedirectURL:  "http://127.0.0.1/callback",
		HTTPClient:   srv.Client(),
	})

	state, err := oidc.RandomBase64URL(16)
	require.NoError(t, err)
	issuedNonce, err = oidc.RandomBase64URL(16)
	require.NoError(t, err)
	verifier, err := oidc.RandomBase64URL(32)
	require.NoError(t, err)

	authURL, err := client.AuthURL(context.Background(), state, issuedNonce, verifier)
	require.NoError(t, err)
	parsed, err := url.Parse(authURL)
	require.NoError(t, err)
	assert.Equal(t, "S256", parsed.Query().Get("code_challenge_method"))
	assert.Equal(t, oidc.PKCEChallenge(verifier), parsed.Query().Get("code_challenge"))
	assert.Equal(t, state, parsed.Query().Get("state"))

	claims, err := client.ExchangeAndVerify(context.Background(), "code-1", verifier, issuedNonce)
	require.NoError(t, err)
	assert.Equal(t, "sub-123", claims.Subject)
	assert.Equal(t, "alice", claims.PreferredUsername)

	// Reject tampered signature
	validTok := signRS256JWT(t, priv,
		map[string]any{"alg": "RS256", "kid": "key-1"},
		map[string]any{"iss": srvURL, "sub": "sub-1", "aud": "koito-client", "exp": time.Now().Add(time.Minute).Unix(), "nonce": issuedNonce},
	)
	nextIDToken = validTok[:len(validTok)-4] + "XXXX"
	_, err = client.ExchangeAndVerify(context.Background(), "code-1", verifier, issuedNonce)
	require.Error(t, err)

	// Reject alg=none
	hb, _ := json.Marshal(map[string]any{"alg": "none"})
	pb, _ := json.Marshal(map[string]any{"iss": srvURL, "sub": "sub-1", "aud": "koito-client", "exp": time.Now().Add(time.Minute).Unix()})
	nextIDToken = base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb) + ".sig"
	_, err = client.ExchangeAndVerify(context.Background(), "code-1", verifier, issuedNonce)
	require.Error(t, err)

	// Reject expired token
	nextIDToken = signRS256JWT(t, priv,
		map[string]any{"alg": "RS256", "kid": "key-1"},
		map[string]any{"iss": srvURL, "sub": "sub-1", "aud": "koito-client", "exp": time.Now().Add(-5 * time.Minute).Unix(), "nonce": issuedNonce},
	)
	_, err = client.ExchangeAndVerify(context.Background(), "code-1", verifier, issuedNonce)
	require.Error(t, err)

	// Reject nonce mismatch
	nextIDToken = signRS256JWT(t, priv,
		map[string]any{"alg": "RS256", "kid": "key-1"},
		map[string]any{"iss": srvURL, "sub": "sub-1", "aud": "koito-client", "exp": time.Now().Add(5 * time.Minute).Unix(), "nonce": "wrong"},
	)
	_, err = client.ExchangeAndVerify(context.Background(), "code-1", verifier, issuedNonce)
	require.Error(t, err)
}
