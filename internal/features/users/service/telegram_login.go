package users_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	"time"
)

func (s *UsersService) LoginWithTelegram(ctx context.Context, idToken string) (domain.User, core_service_tokens.TokenPair, error) {

	tgData, err := s.tgVerifier.VerifyIDToken(ctx, idToken)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("telegram auth invalid: %w: %v", core_errors.ErrUnauthorized, err)
	}

	userDomain, err := s.usersRepository.GetOrCreateByTelegramID(ctx, tgData.ID, tgData.FirstName)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("get or create user by telegram id: %w", err)
	}

	accessClaims := core_service_tokens.TokenClaims{
		UserID:  userDomain.ID,
		Roles:   userDomain.Roles,
		IsGuest: userDomain.IsGuest,
	}

	accessToken, err := s.tokenManager.Generate(accessClaims, core_service_tokens.TypeAccess, 15*time.Minute)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshClaims := core_service_tokens.TokenClaims{UserID: userDomain.ID}

	refreshToken, err := s.tokenManager.Generate(refreshClaims, core_service_tokens.TypeRefresh, core_service_tokens.RefreshTokenTTL)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}

	return userDomain, core_service_tokens.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
