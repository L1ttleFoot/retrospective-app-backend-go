package core_telegram

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
)

const (
	defaultJWKSURL = "https://oauth.telegram.org/.well-known/jwks.json"
	telegramIssuer = "https://oauth.telegram.org"
	jwksTTL        = time.Hour
	clockSkew      = 60 * time.Second
	maxJWKSSize    = 1 << 20
)

type Verifier struct {
	clientID   string
	jwksURL    string
	httpClient *http.Client

	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	loadedAt  time.Time
	lastFetch time.Time
}

func NewIDTokenVerifier(clientID string) *Verifier {
	return &Verifier{
		clientID:   clientID,
		jwksURL:    defaultJWKSURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type idTokenClaims struct {
	Iss               string          `json:"iss"`
	Aud               json.RawMessage `json:"aud"`
	Exp               int64           `json:"exp"`
	ID                int64           `json:"id"`
	Sub               string          `json:"sub"`
	Name              string          `json:"name"`
	GivenName         string          `json:"given_name"`
	FamilyName        string          `json:"family_name"`
	Username          string          `json:"username"`
	PreferredUsername string          `json:"preferred_username"`
}

func (v *Verifier) VerifyIDToken(ctx context.Context, idToken string) (domain.TelegramAuthData, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return domain.TelegramAuthData{}, fmt.Errorf("malformed id token: %w", core_errors.ErrUnauthorized)
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return domain.TelegramAuthData{}, fmt.Errorf("decode id token header: %w", core_errors.ErrUnauthorized)
	}

	var header jwtHeader
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return domain.TelegramAuthData{}, fmt.Errorf("parse id token header: %w", core_errors.ErrUnauthorized)
	}

	if header.Alg != "RS256" || header.Kid == "" {
		return domain.TelegramAuthData{}, fmt.Errorf("unsupported id token header: %w", core_errors.ErrUnauthorized)
	}

	key, err := v.key(ctx, header.Kid)
	if err != nil {
		return domain.TelegramAuthData{}, err
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return domain.TelegramAuthData{}, fmt.Errorf("decode id token signature: %w", core_errors.ErrUnauthorized)
	}

	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return domain.TelegramAuthData{}, fmt.Errorf("invalid id token signature: %w", core_errors.ErrUnauthorized)
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return domain.TelegramAuthData{}, fmt.Errorf("decode id token payload: %w", core_errors.ErrUnauthorized)
	}

	var claims idTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return domain.TelegramAuthData{}, fmt.Errorf("parse id token payload: %w", core_errors.ErrUnauthorized)
	}

	if claims.Iss != telegramIssuer {
		return domain.TelegramAuthData{}, fmt.Errorf("invalid id token issuer %q: %w", claims.Iss, core_errors.ErrUnauthorized)
	}

	// aud приходит строкой или числом, поэтому сравниваем с сырым JSON без кавычек.
	if strings.Trim(string(claims.Aud), `"`) != v.clientID {
		return domain.TelegramAuthData{}, fmt.Errorf("invalid id token audience: %w", core_errors.ErrUnauthorized)
	}

	if claims.Exp <= 0 || time.Now().Unix() > claims.Exp+int64(clockSkew/time.Second) {
		return domain.TelegramAuthData{}, fmt.Errorf("id token expired: %w", core_errors.ErrUnauthorized)
	}

	id := claims.ID
	if id == 0 {
		id, _ = strconv.ParseInt(claims.Sub, 10, 64)
	}

	if id == 0 {
		return domain.TelegramAuthData{}, fmt.Errorf("id token has no telegram id: %w", core_errors.ErrUnauthorized)
	}

	firstName := claims.GivenName
	if firstName == "" {
		firstName = claims.Name
	}

	username := claims.PreferredUsername
	if username == "" {
		username = claims.Username
	}

	return domain.TelegramAuthData{
		ID:        id,
		FirstName: firstName,
		LastName:  claims.FamilyName,
		Username:  username,
	}, nil
}

func (v *Verifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	cached, hasCached := v.keys[kid]
	fresh := hasCached && time.Since(v.loadedAt) < jwksTTL
	v.mu.RUnlock()

	if fresh {
		return cached, nil
	}

	if !v.reserveFetch() {
		if hasCached {
			return cached, nil
		}

		return nil, unknownKeyErr(kid)
	}

	if err := v.fetchJWKS(ctx); err != nil {
		return nil, fmt.Errorf("fetch telegram jwks: %w", err)
	}

	v.mu.RLock()
	key, ok := v.keys[kid]
	v.mu.RUnlock()

	if !ok {
		return nil, unknownKeyErr(kid)
	}

	return key, nil
}

func (v *Verifier) reserveFetch() bool {
	v.mu.Lock()
	defer v.mu.Unlock()

	now := time.Now()

	if !v.lastFetch.IsZero() && now.Sub(v.lastFetch) < time.Minute {
		return false
	}

	v.lastFetch = now

	return true
}

func unknownKeyErr(kid string) error {
	return fmt.Errorf("unknown id token key id %q: %w", kid, core_errors.ErrUnauthorized)
}

func (v *Verifier) fetchJWKS(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return fmt.Errorf("build jwks request: %w", err)
	}

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request jwks: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks status %d", resp.StatusCode)
	}

	var payload struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}

	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJWKSSize)).Decode(&payload); err != nil {
		return fmt.Errorf("decode jwks: %w", err)
	}

	keys := make(map[string]*rsa.PublicKey, len(payload.Keys))

	for _, k := range payload.Keys {
		if k.Kid == "" || k.Kty != "RSA" {
			continue
		}

		pub, err := parseRSAPublicKey(k.N, k.E)
		if err != nil {
			continue
		}

		keys[k.Kid] = pub
	}

	if len(keys) == 0 {
		return fmt.Errorf("jwks contains no rsa keys")
	}

	v.mu.Lock()
	v.keys = keys
	v.loadedAt = time.Now()
	v.mu.Unlock()

	return nil
}

func parseRSAPublicKey(encodedN, encodedE string) (*rsa.PublicKey, error) {
	n, err := base64.RawURLEncoding.DecodeString(encodedN)
	if err != nil {
		return nil, fmt.Errorf("decode jwks modulus: %w", err)
	}

	e, err := base64.RawURLEncoding.DecodeString(encodedE)
	if err != nil {
		return nil, fmt.Errorf("decode jwks exponent: %w", err)
	}

	exponent := new(big.Int).SetBytes(e).Int64()
	if len(n) == 0 || exponent <= 0 {
		return nil, fmt.Errorf("invalid jwks rsa key")
	}

	return &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(exponent)}, nil
}
