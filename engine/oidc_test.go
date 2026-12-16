package engine_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gabehf/koito/engine/handlers"
	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/oidc"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func signEngineTestJWT(t *testing.T, priv *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	hb, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": "eng-k1", "typ": "JWT"})
	pb, _ := json.Marshal(claims)
	input := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
	sum := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	require.NoError(t, err)
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestOIDCEndToEndAndAccountLinking(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	var providerURL string
	var capturedNonce string
	var currentSub = "oidc-sub-001"
	var currentUsername = "OIDC.User!"
	var currentEmail = "oidcuser@example.com"

	idpMux := http.NewServeMux()
	idpMux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(oidc.DiscoveryDoc{
			Issuer:                providerURL,
			AuthorizationEndpoint: providerURL + "/auth",
			TokenEndpoint:         providerURL + "/token",
			JwksURI:               providerURL + "/jwks",
		})
	})
	idpMux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(oidc.JWKS{
			Keys: []oidc.JWK{{
				Kty: "RSA",
				Kid: "eng-k1",
				Use: "sig",
				N:   base64.RawURLEncoding.EncodeToString(priv.PublicKey.N.Bytes()),
				E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(priv.PublicKey.E)).Bytes()),
			}},
		})
	})
	idpMux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		tok := signEngineTestJWT(t, priv, map[string]any{
			"iss":                providerURL,
			"sub":                currentSub,
			"aud":                "koito-app",
			"exp":                time.Now().Add(10 * time.Minute).Unix(),
			"nonce":              capturedNonce,
			"preferred_username": currentUsername,
			"email":              currentEmail,
			"name":               "OIDC Display",
		})
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "id_token": tok})
	})

	idpSrv := httptest.NewServer(idpMux)
	defer idpSrv.Close()
	providerURL = idpSrv.URL

	r := chi.NewRouter()
	var appSrvURL string
	oidcClient := oidc.NewClient(oidc.ProviderConfig{
		Issuer:      providerURL,
		ClientID:    "koito-app",
		RedirectURL: "http://127.0.0.1/callback",
		HTTPClient:  idpSrv.Client(),
	})
	svc := handlers.NewOIDCServiceWithClient(store, oidcClient, true)
	r.Get("/apis/web/v1/auth/oidc/login", svc.LoginHandler())
	r.Get("/apis/web/v1/auth/oidc/callback", svc.CallbackHandler())
	r.Group(func(r chi.Router) {
		r.Use(middleware.Authenticate(store, middleware.AuthModeSessionOrAPIKey))
		r.Get("/apis/web/v1/user", handlers.MeHandler())
		r.Get("/apis/web/v1/user/oidc", handlers.ListOIDCIdentitiesHandler(store))
		r.Delete("/apis/web/v1/user/oidc/{id}", handlers.UnlinkOIDCIdentityHandler(store))
	})

	appSrv := httptest.NewServer(r)
	defer appSrv.Close()
	appSrvURL = appSrv.URL

	// 1. Login + auto-register flow
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{
		Jar: jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	loginResp, err := hc.Get(appSrvURL + "/apis/web/v1/auth/oidc/login")
	require.NoError(t, err)
	loginResp.Body.Close()
	require.Equal(t, http.StatusFound, loginResp.StatusCode)
	loc, err := url.Parse(loginResp.Header.Get("Location"))
	require.NoError(t, err)
	state := loc.Query().Get("state")
	capturedNonce = loc.Query().Get("nonce")

	// 2. Callback with invalid state must reject (CSRF protection)
	badCb, err := hc.Get(appSrvURL + "/apis/web/v1/auth/oidc/callback?code=c1&state=tampered")
	require.NoError(t, err)
	badCb.Body.Close()
	assert.Contains(t, badCb.Header.Get("Location"), "oidc_error=")

	// 3. Valid callback redirects to / and sets koito_session
	loginResp2, err := hc.Get(appSrvURL + "/apis/web/v1/auth/oidc/login")
	require.NoError(t, err)
	loginResp2.Body.Close()
	loc2, _ := url.Parse(loginResp2.Header.Get("Location"))
	state = loc2.Query().Get("state")
	capturedNonce = loc2.Query().Get("nonce")

	cbResp, err := hc.Get(appSrvURL + "/apis/web/v1/auth/oidc/callback?code=ok-code&state=" + url.QueryEscape(state))
	require.NoError(t, err)
	cbResp.Body.Close()
	assert.Equal(t, "/", cbResp.Header.Get("Location"))

	// Check logged in user created via /user
	meResp, err := hc.Get(appSrvURL + "/apis/web/v1/user")
	require.NoError(t, err)
	var userPayload struct {
		ID       int32  `json:"id"`
		Username string `json:"username"`
	}
	require.NoError(t, json.NewDecoder(meResp.Body).Decode(&userPayload))
	meResp.Body.Close()
	assert.Equal(t, "oidc.user", userPayload.Username)

	// 4. List & unlink SSO identity
	listResp, err := hc.Get(appSrvURL + "/apis/web/v1/user/oidc")
	require.NoError(t, err)
	var idents []struct {
		ID      int32  `json:"id"`
		Subject string `json:"subject"`
	}
	require.NoError(t, json.NewDecoder(listResp.Body).Decode(&idents))
	listResp.Body.Close()
	require.Len(t, idents, 1)
	assert.Equal(t, "oidc-sub-001", idents[0].Subject)

	delReq, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/apis/web/v1/user/oidc/%d", appSrvURL, idents[0].ID), nil)
	delResp, err := hc.Do(delReq)
	require.NoError(t, err)
	delResp.Body.Close()
	assert.Equal(t, http.StatusNoContent, delResp.StatusCode)

	// 5. Repeat link via ?mode=link on same logged-in user
	currentSub = "oidc-sub-002"
	linkLogin, err := hc.Get(appSrvURL + "/apis/web/v1/auth/oidc/login?mode=link")
	require.NoError(t, err)
	linkLogin.Body.Close()
	require.Equal(t, http.StatusFound, linkLogin.StatusCode)
	loc3, _ := url.Parse(linkLogin.Header.Get("Location"))
	capturedNonce = loc3.Query().Get("nonce")

	cbLink, err := hc.Get(appSrvURL + "/apis/web/v1/auth/oidc/callback?code=c2&state=" + url.QueryEscape(loc3.Query().Get("state")))
	require.NoError(t, err)
	cbLink.Body.Close()
	assert.Equal(t, "/", cbLink.Header.Get("Location"))

	listResp2, err := hc.Get(appSrvURL + "/apis/web/v1/user/oidc")
	require.NoError(t, err)
	require.NoError(t, json.NewDecoder(listResp2.Body).Decode(&idents))
	listResp2.Body.Close()
	require.Len(t, idents, 1)
	assert.Equal(t, "oidc-sub-002", idents[0].Subject)
}
