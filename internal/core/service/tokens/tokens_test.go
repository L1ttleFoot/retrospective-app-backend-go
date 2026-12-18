package core_service_tokens

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTokens_GenerateParseIsGuest(t *testing.T) {
	manager := NewTokenManager(Config{
		AccessSecret:  "test-access-secret",
		RefreshSecret: "test-refresh-secret",
	})

	cases := []struct {
		name    string
		isGuest bool
	}{
		{name: "гость", isGuest: true},
		{name: "обычный пользователь", isGuest: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token, err := manager.Generate(
				TokenClaims{UserID: "g1", Roles: []string{"USER"}, IsGuest: tc.isGuest},
				TypeAccess,
				15*time.Minute,
			)
			require.NoError(t, err)
			require.NotEmpty(t, token)

			claims, err := manager.Parse(token, TypeAccess)
			require.NoError(t, err)
			require.Equal(t, "g1", claims.UserID)
			require.Equal(t, []string{"USER"}, claims.Roles)
			require.Equal(t, tc.isGuest, claims.IsGuest)
		})
	}
}
