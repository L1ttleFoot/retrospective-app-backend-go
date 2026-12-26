package users_service

import (
	"context"
	"testing"

	"golang-clean-server/internal/core/domain"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"

	"github.com/stretchr/testify/require"
)

func TestUsersService_RefreshTokens_KeepsGuestFlag(t *testing.T) {
	repository := &fakeUsersRepository{
		getUser: domain.User{
			ID:          "g1",
			Username:    "",
			DisplayName: "Аня",
			Roles:       []string{"USER"},
			IsGuest:     true,
		},
	}
	tokenManager := &fakeTokenManager{parseUserID: "g1"}
	service := NewUsersService(
		repository,
		fakeHasher{},
		tokenManager,
		&fakeIDTokenVerifier{},
	)

	user, tokens, err := service.RefreshTokens(context.Background(), "ref-token")
	require.NoError(t, err)
	require.Equal(t, "g1", user.ID)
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
