package users_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	"strings"
	"time"
	"unicode/utf8"
)

func (s *UsersService) LoginGuest(ctx context.Context, displayName string) (domain.User, error) {

	name := strings.TrimSpace(displayName)
	if name == "" || utf8.RuneCountInString(name) > 50 {
		return domain.User{}, fmt.Errorf("display name: %w", core_errors.ErrInvalidArgument)
	}

	domainUser, err := s.usersRepository.GuestAuth(ctx, name)
	if err != nil {
		return domain.User{}, fmt.Errorf("login user as guest: %w", err)
	}

	accessClaims := core_service_tokens.TokenClaims{
		UserID:  domainUser.ID,
		Roles:   domainUser.Roles,
		IsGuest: true,
	}

	accessToken, err := s.tokenManager.Generate(accessClaims, core_service_tokens.TypeAccess, 15*time.Minute)
	if err != nil {
		return domain.User{}, fmt.Errorf("generate token: %w", err)
	}

	refreshClaims := core_service_tokens.TokenClaims{UserID: domainUser.ID}

	refreshToken, err := s.tokenManager.Generate(refreshClaims, core_service_tokens.TypeRefresh, core_service_tokens.RefreshTokenTTL)
	if err != nil {
		return domain.User{}, fmt.Errorf("generate token: %w", err)
	}

	domainUser.AccessToken = accessToken
	domainUser.RefreshToken = refreshToken
	domainUser.IsGuest = true

	return domainUser, nil
}
