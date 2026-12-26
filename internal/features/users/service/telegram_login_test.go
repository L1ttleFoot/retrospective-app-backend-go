package users_service

import (
	"context"
	"errors"
	"testing"

	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"

	"github.com/stretchr/testify/require"
)

func TestUsersService_LoginWithTelegram_Success(t *testing.T) {
	tgID := int64(42)

	verifier := &fakeIDTokenVerifier{
		data: domain.TelegramAuthData{ID: tgID, FirstName: "Ivan", Username: "ivan"},
	}

	repository := &fakeUsersRepository{
		user: domain.User{ID: "user-1", Username: "ivan", TelegramID: &tgID, Roles: []string{"user"}},
	}

	service := NewUsersService(repository, fakeHasher{}, &fakeTokenManager{}, verifier)

	user, tokens, err := service.LoginWithTelegram(context.Background(), "id-token")
	require.NoError(t, err)
	require.Equal(t, 1, verifier.calls)
	require.Equal(t, 1, repository.getOrCreateCalls)
	require.Equal(t, "user-1", user.ID)
	require.Equal(t, "generated-acc", tokens.AccessToken)
	require.Equal(t, "generated-ref", tokens.RefreshToken)
	require.Equal(t, &tgID, user.TelegramID)
	require.Equal(t, []string{"user"}, user.Roles)
	require.False(t, user.IsGuest)
}

func TestUsersService_LoginWithTelegram_VerifierError(t *testing.T) {
	verifier := &fakeIDTokenVerifier{err: errors.New("bad signature")}

	repository := &fakeUsersRepository{}

	service := NewUsersService(repository, fakeHasher{}, &fakeTokenManager{}, verifier)

	_, _, err := service.LoginWithTelegram(context.Background(), "id-token")
	require.ErrorIs(t, err, core_errors.ErrUnauthorized)
	require.Equal(t, 0, repository.getOrCreateCalls)
}
