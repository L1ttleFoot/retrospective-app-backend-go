package users_service

import (
	"context"
	"strings"
	"testing"

	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"

	"github.com/stretchr/testify/require"
)

func TestUsersService_LoginGuest_Success(t *testing.T) {
	repository := &fakeUsersRepository{
		guestUser: domain.User{
			ID:          "g1",
			DisplayName: "Аня",
			Roles:       []string{"USER"},
			IsGuest:     true,
		},
	}

	tokenManager := &fakeTokenManager{}
	service := NewUsersService(repository, fakeHasher{}, tokenManager, &fakeIDTokenVerifier{})

	user, tokens, err := service.LoginGuest(context.Background(), "  Аня  ")
	require.NoError(t, err)
	require.Equal(t, 1, repository.guestCalls)
	require.Equal(t, "Аня", repository.guestDisplayName)
	require.Equal(t, "g1", user.ID)
	require.Equal(t, "Аня", user.DisplayName)
	require.True(t, user.IsGuest)
	require.Equal(t, []string{"USER"}, user.Roles)
	require.Equal(t, "generated-acc", tokens.AccessToken)
	require.Equal(t, "generated-ref", tokens.RefreshToken)

	require.Len(t, tokenManager.generated, 2)
	require.Equal(t, core_service_tokens.TokenClaims{UserID: "g1", Roles: []string{"USER"}, IsGuest: true}, tokenManager.generated[0].claims)
	require.Equal(t, core_service_tokens.TypeAccess, tokenManager.generated[0].tokenType)
	require.Equal(t, core_service_tokens.TokenClaims{UserID: "g1"}, tokenManager.generated[1].claims)
	require.Equal(t, core_service_tokens.TypeRefresh, tokenManager.generated[1].tokenType)
}

func TestUsersService_LoginGuest_BlankName(t *testing.T) {
	repository := &fakeUsersRepository{}

	service := NewUsersService(repository, fakeHasher{}, &fakeTokenManager{}, &fakeIDTokenVerifier{})

	_, _, err := service.LoginGuest(context.Background(), "   ")
	require.ErrorIs(t, err, core_errors.ErrInvalidArgument)
	require.Equal(t, 0, repository.guestCalls)
}

func TestUsersService_LoginGuest_TooLongName(t *testing.T) {
	repository := &fakeUsersRepository{}

	service := NewUsersService(repository, fakeHasher{}, &fakeTokenManager{}, &fakeIDTokenVerifier{})

	_, _, err := service.LoginGuest(context.Background(), strings.Repeat("я", 51))
	require.ErrorIs(t, err, core_errors.ErrInvalidArgument)
	require.Equal(t, 0, repository.guestCalls)
}
