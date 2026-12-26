package users_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	"time"
)

func (s *UsersService) RefreshTokens(ctx context.Context, refreshToken string) (domain.User, core_service_tokens.TokenPair, error) {

	claims, err := s.tokenManager.Parse(refreshToken, core_service_tokens.TypeRefresh)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("Invalid or expired refresh token: %w", err)
	}

	userDomain, err := s.usersRepository.GetUser(ctx, claims.UserID)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("refresh tokens: %w", err)
	}

	accessClaims := core_service_tokens.TokenClaims{
		UserID:  claims.UserID,
		Roles:   userDomain.Roles,
		IsGuest: userDomain.IsGuest,
	}

	newAccessToken, err := s.tokenManager.Generate(accessClaims, core_service_tokens.TypeAccess, 15*time.Minute)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("Unable to generate access token: %w", err)
	}

	refreshClaims := core_service_tokens.TokenClaims{UserID: claims.UserID}

	newRefreshToken, err := s.tokenManager.Generate(refreshClaims, core_service_tokens.TypeRefresh, core_service_tokens.RefreshTokenTTL)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("Unable to generate refresh token: %w", err)
	}

	return userDomain, core_service_tokens.TokenPair{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
