package handlers

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gabehf/koito/engine/middleware"
	"github.com/gabehf/koito/internal/cfg"
	"github.com/gabehf/koito/internal/db"
	"github.com/gabehf/koito/internal/memkv"
	"github.com/gabehf/koito/internal/models"
	"github.com/gabehf/koito/internal/oidc"
	"github.com/gabehf/koito/internal/utils"
	"github.com/google/uuid"
)

const oidcStateCookieName = "koito_oidc_state"

type oidcStateRecord struct {
	State      string
	Nonce      string
	Verifier   string
	LinkUserID int32
	ExpiresAt  time.Time
}

type OIDCService struct {
	store        db.DB
	client       *oidc.Client
	autoRegister bool
}

func NewOIDCServiceFromCfg(store db.DB) *OIDCService {
	if !cfg.OidcEnabled() {
		return &OIDCService{store: store}
	}
	client := oidc.NewClient(oidc.ProviderConfig{
		Issuer:       cfg.OidcIssuer(),
		ClientID:     cfg.OidcClientID(),
		ClientSecret: cfg.OidcClientSecret(),
		RedirectURL:  cfg.OidcRedirectURL(),
		Scopes:       cfg.OidcScopes(),
	})
	return &OIDCService{
		store:        store,
		client:       client,
		autoRegister: cfg.OidcAutoRegister(),
	}
}

func NewOIDCServiceWithClient(store db.DB, client *oidc.Client, autoRegister bool) *OIDCService {
	return &OIDCService{
		store:        store,
		client:       client,
		autoRegister: autoRegister,
	}
}

func (s *OIDCService) Enabled() bool {
	return s != nil && s.client != nil
}

func oidcRedirectError(w http.ResponseWriter, r *http.Request, msg string) {
	http.Redirect(w, r, "/?oidc_error="+url.QueryEscape(msg), http.StatusFound)
}

func clearOIDCStateCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     oidcStateCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *OIDCService) LoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Enabled() {
			utils.WriteError(w, "OIDC is not configured", http.StatusNotFound)
			return
		}
		var linkUserID int32
		if r.URL.Query().Get("mode") == "link" {
			c, err := r.Cookie("koito_session")
			if err != nil {
				utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			sid, err := uuid.Parse(c.Value)
			if err != nil {
				utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			u, err := s.store.GetUserBySession(r.Context(), sid)
			if err != nil || u == nil {
				utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			linkUserID = u.ID
		}

		state, err1 := oidc.RandomBase64URL(24)
		nonce, err2 := oidc.RandomBase64URL(24)
		verifier, err3 := oidc.RandomBase64URL(32)
		cookieKey, err4 := oidc.RandomBase64URL(24)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			utils.WriteError(w, "failed to initialize OIDC login", http.StatusInternalServerError)
			return
		}

		authURL, err := s.client.AuthURL(r.Context(), state, nonce, verifier)
		if err != nil {
			utils.WriteError(w, "OIDC provider unavailable", http.StatusBadGateway)
			return
		}

		memkv.Store.Set("oidc:"+cookieKey, oidcStateRecord{
			State:      state,
			Nonce:      nonce,
			Verifier:   verifier,
			LinkUserID: linkUserID,
			ExpiresAt:  time.Now().Add(10 * time.Minute),
		}, 10*time.Minute)

		http.SetCookie(w, &http.Cookie{
			Name:     oidcStateCookieName,
			Value:    cookieKey,
			Path:     "/",
			MaxAge:   600,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, authURL, http.StatusFound)
	}
}

var oidcNonUsernameRe = regexp.MustCompile(`[^a-zA-Z0-9_.-]+`)

func sanitizeOIDCUsername(preferred, email, subject string) string {
	base := strings.TrimSpace(preferred)
	if base == "" && email != "" {
		if at := strings.IndexByte(email, '@'); at > 0 {
			base = email[:at]
		}
	}
	if base == "" {
		base = "sso_" + subject
	}
	base = strings.ToLower(oidcNonUsernameRe.ReplaceAllString(base, "_"))
	base = strings.Trim(base, "_.-")
	if base == "" {
		base = "sso_user"
	}
	if len(base) > 24 {
		base = base[:24]
	}
	return base
}

func (s *OIDCService) provisionOIDCUser(ctx context.Context, claims *oidc.IDClaims) (*models.User, error) {
	base := sanitizeOIDCUsername(claims.PreferredUsername, claims.Email, claims.Subject)
	username := base
	for i := 0; i < 20; i++ {
		if i > 0 {
			suf, _ := utils.GenerateRandomString(4)
			username = fmt.Sprintf("%s_%s", base, strings.ToLower(suf))
			if len(username) > 32 {
				username = username[:32]
			}
		}
		existing, err := s.store.GetUserByUsername(ctx, username)
		if err != nil {
			return nil, err
		}
		if existing == nil {
			break
		}
	}
	pw, err := utils.GenerateRandomString(32)
	if err != nil {
		return nil, err
	}
	user, err := s.store.SaveUser(ctx, db.SaveUserOpts{
		Username: username,
		Password: pw,
		Role:     models.UserRoleUser,
	})
	if err != nil {
		return nil, err
	}
	if claims.Name != "" {
		dn := claims.Name
		if len(dn) > 64 {
			dn = dn[:64]
		}
		_ = s.store.UpdateUser(ctx, db.UpdateUserOpts{ID: user.ID, DisplayName: &dn})
	}
	if key, err := utils.GenerateRandomString(48); err == nil {
		_, _ = s.store.SaveApiKey(ctx, db.SaveApiKeyOpts{Key: key, UserID: user.ID, Label: "Default"})
	}
	return user, nil
}

func (s *OIDCService) CallbackHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clearOIDCStateCookie(w)
		if !s.Enabled() {
			oidcRedirectError(w, r, "OIDC is not configured")
			return
		}
		if errMsg := r.URL.Query().Get("error"); errMsg != "" {
			oidcRedirectError(w, r, errMsg)
			return
		}

		c, err := r.Cookie(oidcStateCookieName)
		if err != nil || c.Value == "" {
			oidcRedirectError(w, r, "Missing OIDC state cookie")
			return
		}
		kvKey := "oidc:" + c.Value
		rawRec, ok := memkv.Store.Get(kvKey)
		memkv.Store.Delete(kvKey)
		if !ok {
			oidcRedirectError(w, r, "OIDC session expired")
			return
		}
		rec, ok := rawRec.(oidcStateRecord)
		if !ok || time.Now().After(rec.ExpiresAt) {
			oidcRedirectError(w, r, "OIDC session expired")
			return
		}
		queryState := r.URL.Query().Get("state")
		if len(queryState) == 0 || subtle.ConstantTimeCompare([]byte(rec.State), []byte(queryState)) != 1 {
			oidcRedirectError(w, r, "Invalid OIDC state")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			oidcRedirectError(w, r, "Missing authorization code")
			return
		}

		claims, err := s.client.ExchangeAndVerify(r.Context(), code, rec.Verifier, rec.Nonce)
		if err != nil {
			oidcRedirectError(w, r, "Token verification failed")
			return
		}

		ctx := r.Context()
		if rec.LinkUserID > 0 {
			if err := s.store.LinkOIDCIdentity(ctx, rec.LinkUserID, claims.Issuer, claims.Subject, claims.Email); err != nil {
				oidcRedirectError(w, r, "Could not link OIDC identity (already linked?)")
				return
			}
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}

		user, err := s.store.GetUserByOIDCSubject(ctx, claims.Issuer, claims.Subject)
		if err != nil {
			oidcRedirectError(w, r, "Failed to look up user")
			return
		}
		if user == nil {
			if !s.autoRegister {
				oidcRedirectError(w, r, "Account auto-registration via SSO is disabled")
				return
			}
			user, err = s.provisionOIDCUser(ctx, claims)
			if err != nil {
				oidcRedirectError(w, r, "Failed to create account")
				return
			}
			if err := s.store.LinkOIDCIdentity(ctx, user.ID, claims.Issuer, claims.Subject, claims.Email); err != nil {
				oidcRedirectError(w, r, "Failed to link created account")
				return
			}
		}

		expiresAt := time.Now().Add(30 * 24 * time.Hour)
		session, err := s.store.SaveSession(ctx, user.ID, expiresAt, true)
		if err != nil {
			oidcRedirectError(w, r, "Failed to create login session")
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "koito_session",
			Value:    session.ID.String(),
			Expires:  expiresAt,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func ListOIDCIdentitiesHandler(store db.OIDCStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := middleware.GetUserFromContext(r.Context())
		if u == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		items, err := store.GetOIDCIdentitiesByUserID(r.Context(), u.ID)
		if err != nil {
			utils.WriteError(w, "failed to load SSO connections", http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, http.StatusOK, items)
	}
}

func UnlinkOIDCIdentityHandler(store db.OIDCStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := middleware.GetUserFromContext(r.Context())
		if u == nil {
			utils.WriteError(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		id, err := utils.ParseIDParam(r, "id")
		if err != nil {
			utils.WriteError(w, "invalid identity id", http.StatusBadRequest)
			return
		}
		if err := store.UnlinkOIDCIdentity(r.Context(), id, u.ID); err != nil {
			if errors.Is(err, db.ErrNotFound) {
				utils.WriteError(w, "identity not found", http.StatusNotFound)
				return
			}
			utils.WriteError(w, "failed to unlink SSO connection", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
