package users_service

import (
	"context"
	"time"

	"golang-clean-server/internal/core/domain"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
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

func (f *fakeUsersRepository) CreateGuest(ctx context.Context, displayName string) (domain.User, error) {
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
