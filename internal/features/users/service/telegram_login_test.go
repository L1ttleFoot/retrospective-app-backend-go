package users_service

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"

	"github.com/stretchr/testify/require"
)

type fakeIDTokenVerifier struct {
	data  domain.TelegramAuthData
	err   error
	calls int
}

func (f *fakeIDTokenVerifier) VerifyIDToken(ctx context.Context, idToken string) (domain.TelegramAuthData, error) {
	f.calls++
	return f.data, f.err
}

type fakeUsersRepository struct {
	user             domain.User
	err              error
	getOrCreateCalls int
	guestUser        domain.User
	guestErr         error
	guestCalls       int
	guestDisplayName string
	getUser          domain.User
	getUserErr       error
}

func (f *fakeUsersRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	return user, nil
}

func (f *fakeUsersRepository) GetUser(ctx context.Context, userId string) (domain.User, error) {
	return f.getUser, f.getUserErr
}

func (f *fakeUsersRepository) DeleteUser(ctx context.Context, userId string) error {
	return nil
}

func (f *fakeUsersRepository) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	return domain.User{}, nil
}

func (f *fakeUsersRepository) PatchUser(ctx context.Context, patch domain.User) (domain.User, error) {
	return domain.User{}, nil
}

func (f *fakeUsersRepository) GetOrCreateByTelegramID(ctx context.Context, tgId int64, firstName string) (domain.User, error) {
	f.getOrCreateCalls++
	return f.user, f.err
}

func (f *fakeUsersRepository) GuestAuth(ctx context.Context, displayName string) (domain.User, error) {
	f.guestCalls++
	f.guestDisplayName = displayName
	return f.guestUser, f.guestErr
}

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return password, nil }
func (fakeHasher) Compare(hash, password string) error  { return nil }

type fakeGeneratedToken struct {
	claims    core_service_tokens.TokenClaims
	tokenType core_service_tokens.TokenType
	ttl       time.Duration
}

type fakeTokenManager struct {
	parseUserID string
	generated   []fakeGeneratedToken
}

func (f *fakeTokenManager) Generate(claims core_service_tokens.TokenClaims, tokenType core_service_tokens.TokenType, ttl time.Duration) (string, error) {
	f.generated = append(f.generated, fakeGeneratedToken{claims: claims, tokenType: tokenType, ttl: ttl})
	return "generated-" + string(tokenType), nil
}

func (f *fakeTokenManager) Parse(token string, tokenType core_service_tokens.TokenType) (*core_service_tokens.TokenClaims, error) {
	return &core_service_tokens.TokenClaims{UserID: f.parseUserID}, nil
}

func TestLoginWithTelegram_Success(t *testing.T) {
	tgID := int64(42)

	verifier := &fakeIDTokenVerifier{
		data: domain.TelegramAuthData{ID: tgID, FirstName: "Ivan", Username: "ivan"},
	}

	repository := &fakeUsersRepository{
		user: domain.User{ID: "user-1", Username: "ivan", TelegramID: &tgID, Roles: []string{"user"}},
	}

	service := NewUsersService(repository, fakeHasher{}, &fakeTokenManager{}, verifier)

	user, err := service.LoginWithTelegram(context.Background(), "id-token")
	require.NoError(t, err)
	require.Equal(t, 1, verifier.calls)
	require.Equal(t, 1, repository.getOrCreateCalls)
	require.Equal(t, "user-1", user.ID)
	require.Equal(t, "generated-acc", user.AccessToken)
	require.Equal(t, "generated-ref", user.RefreshToken)
	require.Equal(t, &tgID, user.TelegramID)
	require.Equal(t, []string{"user"}, user.Roles)
	require.False(t, user.IsGuest)
}

func TestLoginWithTelegram_VerifierError(t *testing.T) {
	verifier := &fakeIDTokenVerifier{err: errors.New("bad signature")}

	repository := &fakeUsersRepository{}

	service := NewUsersService(repository, fakeHasher{}, &fakeTokenManager{}, verifier)

	_, err := service.LoginWithTelegram(context.Background(), "id-token")
	require.ErrorIs(t, err, core_errors.ErrUnauthorized)
	require.Equal(t, 0, repository.getOrCreateCalls)
}
