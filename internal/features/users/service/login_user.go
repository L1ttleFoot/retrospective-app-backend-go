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

type LoginUserDto struct {
	ID       string
	Username string
}

func (s *UsersService) LoginUser(ctx context.Context, user domain.User) (domain.User, error) {

	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user domain: %w", err)
	}

	domainUser, err := s.usersRepository.GetUserByUsername(ctx, user.Username)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			return domain.User{}, fmt.Errorf("incorrect user data: %w", core_errors.ErrUnauthorized)
		}

		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	if err := s.hasher.Compare(domainUser.Password, user.Password); err != nil {
		return domain.User{}, fmt.Errorf("incorrect user data: %w", core_errors.ErrUnauthorized)
	}

	accessClaims := core_service_tokens.TokenClaims{
		UserID:  domainUser.ID,
		Roles:   domainUser.Roles,
		IsGuest: domainUser.IsGuest,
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

	u := domain.NewUser(
		domainUser.ID,
		domainUser.Username,
		domainUser.DisplayName,
		"",
		accessToken,
		refreshToken,
		domainUser.Roles,
		domainUser.IsGuest,
	)

	return u, nil
}
