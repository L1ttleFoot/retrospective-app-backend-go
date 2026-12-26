package core_service_tokens

import (
	"context"
	"time"
)

type ctxKeyClaims string

const claimsKey ctxKeyClaims = "claims"

type TokenType string

const (
	TypeAccess  TokenType = "acc"
	TypeRefresh TokenType = "ref"
)

const RefreshTokenTTL = 15 * 24 * time.Hour

type TokenClaims struct {
	UserID  string
	Roles   []string
	IsGuest bool
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type TokenManager interface {
	Generate(claims TokenClaims, tokenType TokenType, ttl time.Duration) (string, error)
	Parse(token string, tokenType TokenType) (*TokenClaims, error)
}

func WithClaims(ctx context.Context, claims *TokenClaims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

func FromContext(ctx context.Context) *TokenClaims {
	claims, ok := ctx.Value(claimsKey).(*TokenClaims)
	if !ok {
		panic("no claims in context")
	}

	return claims
}

func FromContextOptional(ctx context.Context) *TokenClaims {
	claims, ok := ctx.Value(claimsKey).(*TokenClaims)
	if !ok {
		return nil
	}

	return claims
}
