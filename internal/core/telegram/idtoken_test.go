package core_telegram

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"

	"github.com/stretchr/testify/require"
)

const (
	testClientID = "123456789"
	testKid      = "test-key-1"
)

func newTestKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	return key
}

func jwksHandler(t *testing.T, key *rsa.PublicKey, kid string) http.HandlerFunc {
	t.Helper()

	payload := map[string]any{
		"keys": []map[string]any{
			{
				"kid": kid,
				"kty": "RSA",
				"n":   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
			},
		},
	}

	return func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func newTestVerifier(t *testing.T, handler http.Handler) *Verifier {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	verifier := NewIDTokenVerifier(testClientID)
	verifier.jwksURL = server.URL

	return verifier
}

func validClaims() map[string]any {
	return map[string]any{
		"iss":                telegramIssuer,
		"aud":                testClientID,
		"exp":                time.Now().Add(time.Hour).Unix(),
		"id":                 int64(42),
		"name":               "Ivan Petrov",
		"given_name":         "Ivan",
		"preferred_username": "ivan",
	}
}

func signToken(t *testing.T, key *rsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()

	headerJSON, err := json.Marshal(map[string]any{"alg": "RS256", "typ": "JWT", "kid": kid})
	require.NoError(t, err)

	claimsJSON, err := json.Marshal(claims)
	require.NoError(t, err)

	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(claimsJSON)

	digest := sha256.Sum256([]byte(signingInput))

	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	require.NoError(t, err)

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func TestVerifyIDToken_Valid(t *testing.T) {
	key := newTestKey(t)
	verifier := newTestVerifier(t, jwksHandler(t, &key.PublicKey, testKid))

	data, err := verifier.VerifyIDToken(context.Background(), signToken(t, key, testKid, validClaims()))
	require.NoError(t, err)
	require.Equal(t, domain.TelegramAuthData{
		ID:        42,
		FirstName: "Ivan",
		Username:  "ivan",
	}, data)
}

func TestVerifyIDToken_StringIDAndNumericAudience(t *testing.T) {
	key := newTestKey(t)
	verifier := newTestVerifier(t, jwksHandler(t, &key.PublicKey, testKid))

	claims := map[string]any{
		"iss":                telegramIssuer,
		"aud":                json.Number(testClientID),
		"exp":                time.Now().Add(time.Hour).Unix(),
		"iat":                time.Now().Unix(),
		"sub":                "18303797747825514410",
		"id":                 "368161962",
		"name":               "Leonid Klink",
		"given_name":         "Leonid",
		"family_name":        "Klink",
		"preferred_username": "L1ttl3Foot",
		"picture":            "https://t.me/i/userpic/320/avatar.jpg",
	}

	data, err := verifier.VerifyIDToken(context.Background(), signToken(t, key, testKid, claims))
	require.NoError(t, err)
	require.Equal(t, int64(368161962), data.ID)
	require.Equal(t, "Leonid", data.FirstName)
	require.Equal(t, "Klink", data.LastName)
	require.Equal(t, "L1ttl3Foot", data.Username)
}

func TestVerifyIDToken_Rejects(t *testing.T) {
	key := newTestKey(t)
	otherKey := newTestKey(t)

	tests := []struct {
		name   string
		token  func() string
		kid    string
		claims func() map[string]any
	}{
		{
			name: "чужой aud",
			claims: func() map[string]any {
				claims := validClaims()
				claims["aud"] = "another-client"
				return claims
			},
		},
		{
			name: "просроченный exp",
			claims: func() map[string]any {
				claims := validClaims()
				claims["exp"] = time.Now().Add(-2 * time.Minute).Unix()
				return claims
			},
		},
		{
			name: "нет exp",
			claims: func() map[string]any {
				claims := validClaims()
				delete(claims, "exp")
				return claims
			},
		},
		{
			name: "чужой iss",
			claims: func() map[string]any {
				claims := validClaims()
				claims["iss"] = "https://example.com"
				return claims
			},
		},
		{
			name: "нет telegram id",
			claims: func() map[string]any {
				claims := validClaims()
				delete(claims, "id")
				return claims
			},
		},
		{
			name: "подпись другим ключом",
			token: func() string {
				return signToken(t, otherKey, testKid, validClaims())
			},
		},
		{
			name: "неизвестный kid",
			kid:  "unknown-kid",
			claims: func() map[string]any {
				return validClaims()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kid := testKid
			if tt.kid != "" {
				kid = tt.kid
			}

			verifier := newTestVerifier(t, jwksHandler(t, &key.PublicKey, testKid))

			token := ""
			if tt.token != nil {
				token = tt.token()
			} else {
				token = signToken(t, key, kid, tt.claims())
			}

			_, err := verifier.VerifyIDToken(context.Background(), token)
			require.ErrorIs(t, err, core_errors.ErrUnauthorized)
		})
	}
}

func tokenWithHeader(t *testing.T, header map[string]any, claims map[string]any) string {
	t.Helper()

	headerJSON, err := json.Marshal(header)
	require.NoError(t, err)

	claimsJSON, err := json.Marshal(claims)
	require.NoError(t, err)

	return base64.RawURLEncoding.EncodeToString(headerJSON) + "." +
		base64.RawURLEncoding.EncodeToString(claimsJSON) + ".AAAA"
}

func TestVerifyIDToken_RejectsBadHeader(t *testing.T) {
	key := newTestKey(t)
	verifier := newTestVerifier(t, jwksHandler(t, &key.PublicKey, testKid))

	tests := []struct {
		name   string
		header map[string]any
	}{
		{name: "алгоритм HS256", header: map[string]any{"alg": "HS256", "kid": testKid}},
		{name: "алгоритм none", header: map[string]any{"alg": "none", "kid": testKid}},
		{name: "пустой kid", header: map[string]any{"alg": "RS256", "kid": ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := verifier.VerifyIDToken(context.Background(), tokenWithHeader(t, tt.header, validClaims()))
			require.ErrorIs(t, err, core_errors.ErrUnauthorized)
		})
	}
}

func TestVerifyIDToken_AllowsClockSkew(t *testing.T) {
	key := newTestKey(t)
	verifier := newTestVerifier(t, jwksHandler(t, &key.PublicKey, testKid))

	claims := validClaims()
	claims["exp"] = time.Now().Add(-30 * time.Second).Unix()

	data, err := verifier.VerifyIDToken(context.Background(), signToken(t, key, testKid, claims))
	require.NoError(t, err)
	require.Equal(t, int64(42), data.ID)
}

func TestVerifyIDToken_BrokenJWKS(t *testing.T) {
	key := newTestKey(t)
	token := signToken(t, key, testKid, validClaims())

	tests := []struct {
		name    string
		handler http.Handler
	}{
		{
			name: "сервер недоступен",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}),
		},
		{
			name: "мусор вместо jwks",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = fmt.Fprint(w, "not a json")
			}),
		},
		{
			name: "пустой набор ключей",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = fmt.Fprint(w, `{"keys":[]}`)
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := newTestVerifier(t, tt.handler)

			_, err := verifier.VerifyIDToken(context.Background(), token)
			require.Error(t, err)
		})
	}
}
