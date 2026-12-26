package users_service

import (
	"context"
	"errors"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	"time"
)

func (s *UsersService) LoginUser(ctx context.Context, user domain.User) (domain.User, core_service_tokens.TokenPair, error) {

	if err := user.Validate(); err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("validate user domain: %w", err)
	}

	userDomain, err := s.usersRepository.GetUserByUsername(ctx, user.Username)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("incorrect user data: %w", core_errors.ErrUnauthorized)
		}

		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("get user: %w", err)
	}

	if err := s.hasher.Compare(userDomain.Password, user.Password); err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("incorrect user data: %w", core_errors.ErrUnauthorized)
	}

	accessClaims := core_service_tokens.TokenClaims{
		UserID:  userDomain.ID,
		Roles:   userDomain.Roles,
		IsGuest: userDomain.IsGuest,
	}

	accessToken, err := s.tokenManager.Generate(accessClaims, core_service_tokens.TypeAccess, 15*time.Minute)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("generate token: %w", err)
	}

	refreshClaims := core_service_tokens.TokenClaims{UserID: userDomain.ID}

	refreshToken, err := s.tokenManager.Generate(refreshClaims, core_service_tokens.TypeRefresh, core_service_tokens.RefreshTokenTTL)
	if err != nil {
		return domain.User{}, core_service_tokens.TokenPair{}, fmt.Errorf("generate token: %w", err)
	}

	return userDomain, core_service_tokens.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
