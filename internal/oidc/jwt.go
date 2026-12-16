package oidc

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"
)

type JWK struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type IDClaims struct {
	Issuer            string
	Subject           string
	Audience          []string
	Expiry            int64
	NotBefore         int64
	IssuedAt          int64
	Nonce             string
	Email             string
	Name              string
	PreferredUsername string
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	Typ string `json:"typ"`
}

type rawIDClaims struct {
	Iss               string          `json:"iss"`
	Sub               string          `json:"sub"`
	Aud               json.RawMessage `json:"aud"`
	Exp               int64           `json:"exp"`
	Nbf               int64           `json:"nbf"`
	Iat               int64           `json:"iat"`
	Nonce             string          `json:"nonce"`
	Email             string          `json:"email"`
	Name              string          `json:"name"`
	PreferredUsername string          `json:"preferred_username"`
}

func ParseJWKPublicKey(j JWK) (any, error) {
	switch j.Kty {
	case "RSA":
		nb, err := base64.RawURLEncoding.DecodeString(j.N)
		if err != nil || len(nb) == 0 {
			return nil, errors.New("invalid RSA modulus")
		}
		eb, err := base64.RawURLEncoding.DecodeString(j.E)
		if err != nil || len(eb) == 0 {
			return nil, errors.New("invalid RSA exponent")
		}
		e := int(new(big.Int).SetBytes(eb).Int64())
		if e <= 1 {
			return nil, errors.New("invalid RSA exponent value")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}, nil
	case "EC":
		var curve elliptic.Curve
		switch j.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		case "P-521":
			curve = elliptic.P521()
		default:
			return nil, fmt.Errorf("unsupported EC curve %q", j.Crv)
		}
		xb, err := base64.RawURLEncoding.DecodeString(j.X)
		if err != nil {
			return nil, errors.New("invalid EC X coordinate")
		}
		yb, err := base64.RawURLEncoding.DecodeString(j.Y)
		if err != nil {
			return nil, errors.New("invalid EC Y coordinate")
		}
		return &ecdsa.PublicKey{
			Curve: curve,
			X:     new(big.Int).SetBytes(xb),
			Y:     new(big.Int).SetBytes(yb),
		}, nil
	default:
		return nil, fmt.Errorf("unsupported JWK key type %q", j.Kty)
	}
}

func parseAudience(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		return []string{single}, nil
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	return nil, errors.New("invalid aud claim")
}

func verifySignature(alg string, key any, signingInput string, sig []byte) error {
	var h crypto.Hash
	switch alg {
	case "RS256", "ES256":
		h = crypto.SHA256
	case "RS384", "ES384":
		h = crypto.SHA384
	case "RS512", "ES512":
		h = crypto.SHA512
	default:
		return fmt.Errorf("unsupported JWT signing algorithm %q", alg)
	}

	var digest []byte
	switch h {
	case crypto.SHA256:
		sum := sha256.Sum256([]byte(signingInput))
		digest = sum[:]
	case crypto.SHA384:
		sum := sha512.Sum384([]byte(signingInput))
		digest = sum[:]
	case crypto.SHA512:
		sum := sha512.Sum512([]byte(signingInput))
		digest = sum[:]
	}

	if strings.HasPrefix(alg, "RS") {
		pub, ok := key.(*rsa.PublicKey)
		if !ok {
			return errors.New("key is not RSA public key")
		}
		return rsa.VerifyPKCS1v15(pub, h, digest, sig)
	}

	pub, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return errors.New("key is not ECDSA public key")
	}
	if len(sig) == 0 || len(sig)%2 != 0 {
		return errors.New("invalid ECDSA signature length")
	}
	half := len(sig) / 2
	r := new(big.Int).SetBytes(sig[:half])
	s := new(big.Int).SetBytes(sig[half:])
	if !ecdsa.Verify(pub, digest, r, s) {
		return errors.New("ecdsa signature verification failed")
	}
	return nil
}

func VerifyIDToken(rawToken string, keyLookup func(kid string) (any, error), expectedIssuer, expectedClientID, expectedNonce string, now time.Time) (*IDClaims, error) {
	parts := strings.Split(rawToken, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed JWT")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid JWT header: %w", err)
	}
	var hdr jwtHeader
	if err := json.Unmarshal(headerBytes, &hdr); err != nil {
		return nil, fmt.Errorf("invalid JWT header JSON: %w", err)
	}
	switch hdr.Alg {
	case "RS256", "RS384", "RS512", "ES256", "ES384", "ES512":
	default:
		return nil, fmt.Errorf("rejected JWT algorithm %q", hdr.Alg)
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) == 0 {
		return nil, errors.New("invalid JWT signature encoding")
	}

	pub, err := keyLookup(hdr.Kid)
	if err != nil {
		return nil, err
	}
	if err := verifySignature(hdr.Alg, pub, parts[0]+"."+parts[1], sig); err != nil {
		return nil, fmt.Errorf("signature verification failed: %w", err)
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid JWT payload: %w", err)
	}
	var raw rawIDClaims
	if err := json.Unmarshal(payloadBytes, &raw); err != nil {
		return nil, fmt.Errorf("invalid JWT payload JSON: %w", err)
	}

	auds, err := parseAudience(raw.Aud)
	if err != nil {
		return nil, err
	}

	if expectedIssuer != "" && raw.Iss != expectedIssuer {
		return nil, fmt.Errorf("issuer mismatch: got %q, want %q", raw.Iss, expectedIssuer)
	}
	if raw.Sub == "" {
		return nil, errors.New("missing subject claim")
	}
	if expectedClientID != "" && !slices.Contains(auds, expectedClientID) {
		return nil, errors.New("audience mismatch")
	}

	const skew = int64(60)
	nowUnix := now.Unix()
	if raw.Exp == 0 || nowUnix-skew >= raw.Exp {
		return nil, errors.New("id_token expired")
	}
	if raw.Nbf > 0 && nowUnix+skew < raw.Nbf {
		return nil, errors.New("id_token not yet valid")
	}
	if expectedNonce != "" && subtle.ConstantTimeCompare([]byte(raw.Nonce), []byte(expectedNonce)) != 1 {
		return nil, errors.New("nonce mismatch")
	}

	return &IDClaims{
		Issuer:            raw.Iss,
		Subject:           raw.Sub,
		Audience:          auds,
		Expiry:            raw.Exp,
		NotBefore:         raw.Nbf,
		IssuedAt:          raw.Iat,
		Nonce:             raw.Nonce,
		Email:             raw.Email,
		Name:              raw.Name,
		PreferredUsername: raw.PreferredUsername,
	}, nil
}
