package users_service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	"sort"
	"strings"
	"time"
)

func (s *UsersService) LoginWithTelegram(ctx context.Context, tgData domain.TelegramAuthData) (domain.User, error) {

	if err := verifyTelegramAuth(tgData, s.telegramBotToken); err != nil {
		return domain.User{}, fmt.Errorf("verify telegram auth: %w", err)
	}

	domainUser, err := s.usersRepository.GetOrCreateByTelegramID(ctx, tgData.ID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get or create user by telegram id: %w", err)
	}

	accessClaims := core_service_tokens.TokenClaims{
		UserID: domainUser.ID,
		Roles:  domainUser.Roles,
	}

	accessToken, err := s.tokenManager.Generate(accessClaims, core_service_tokens.TypeAccess, 15*time.Minute)
	if err != nil {
		return domain.User{}, fmt.Errorf("generate access token: %w", err)
	}

	refreshClaims := core_service_tokens.TokenClaims{UserID: domainUser.ID}

	refreshToken, err := s.tokenManager.Generate(refreshClaims, core_service_tokens.TypeRefresh, core_service_tokens.RefreshTokenTTL)
	if err != nil {
		return domain.User{}, fmt.Errorf("generate refresh token: %w", err)
	}

	u := domain.NewUser(
		domainUser.ID,
		domainUser.Username,
		"",
		accessToken,
		refreshToken,
		domainUser.Roles,
	)

	u.TelegramID = domainUser.TelegramID

	return u, nil
}

func verifyTelegramAuth(data domain.TelegramAuthData, botToken string) error {
	if data.ID == 0 || data.AuthDate == 0 || data.Hash == "" {
		return fmt.Errorf("missing required telegram auth fields: %w", core_errors.ErrUnauthorized)
	}

	if time.Now().Unix()-data.AuthDate > 300 {
		return fmt.Errorf("telegram auth data expired: %w", core_errors.ErrUnauthorized)
	}

	var parts []string
	parts = append(parts, fmt.Sprintf("auth_date=%d", data.AuthDate))
	if data.FirstName != "" {
		parts = append(parts, fmt.Sprintf("first_name=%s", data.FirstName))
	}
	parts = append(parts, fmt.Sprintf("id=%d", data.ID))
	if data.LastName != "" {
		parts = append(parts, fmt.Sprintf("last_name=%s", data.LastName))
	}
	if data.PhotoURL != "" {
		parts = append(parts, fmt.Sprintf("photo_url=%s", data.PhotoURL))
	}
	if data.Username != "" {
		parts = append(parts, fmt.Sprintf("username=%s", data.Username))
	}

	sort.Strings(parts)
	dataCheckString := strings.Join(parts, "\n")

	secretKey := sha256.Sum256([]byte(botToken))
	mac := hmac.New(sha256.New, secretKey[:])
	mac.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expectedHash), []byte(data.Hash)) {
		return fmt.Errorf("invalid telegram hash: %w", core_errors.ErrUnauthorized)
	}

	return nil
}
