package users_transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang-clean-server/internal/core/domain"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeUsersService struct {
	loginGuestUser   domain.User
	loginGuestTokens core_service_tokens.TokenPair
	loginGuestErr    error
	loginGuestCalls  int
	loginGuestName   string
	refreshUser      domain.User
	refreshTokens    core_service_tokens.TokenPair
	refreshErr       error
	refreshCalls     int
	refreshToken     string
	loginUserUser    domain.User
	loginUserTokens  core_service_tokens.TokenPair
	loginUserErr     error
	loginUserCalls   int
}

func (f *fakeUsersService) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	return domain.User{}, nil
}

func (f *fakeUsersService) PatchUser(ctx context.Context, id string, user domain.UserPatch) (domain.User, error) {
	return domain.User{}, nil
}

func (f *fakeUsersService) DeleteUser(ctx context.Context, userId string) error {
	return nil
}

func (f *fakeUsersService) LoginUser(ctx context.Context, user domain.User) (domain.User, core_service_tokens.TokenPair, error) {
	f.loginUserCalls++
	return f.loginUserUser, f.loginUserTokens, f.loginUserErr
}

func (f *fakeUsersService) RefreshTokens(ctx context.Context, refreshToken string) (domain.User, core_service_tokens.TokenPair, error) {
	f.refreshCalls++
	f.refreshToken = refreshToken
	return f.refreshUser, f.refreshTokens, f.refreshErr
}

func (f *fakeUsersService) LoginWithTelegram(ctx context.Context, idToken string) (domain.User, core_service_tokens.TokenPair, error) {
	return domain.User{}, core_service_tokens.TokenPair{}, nil
}

func (f *fakeUsersService) LoginGuest(ctx context.Context, displayName string) (domain.User, core_service_tokens.TokenPair, error) {
	f.loginGuestCalls++
	f.loginGuestName = displayName
	return f.loginGuestUser, f.loginGuestTokens, f.loginGuestErr
}

func newTestLogger() *core_logger.Logger {
	return &core_logger.Logger{Logger: zap.NewNop()}
}

func newLoginGuestRequest(t *testing.T, body string) *http.Request {
	req, err := http.NewRequest(http.MethodPost, "/auth/guest", bytes.NewBufferString(body))
	require.NoError(t, err)
	ctx := core_logger.ToContext(req.Context(), newTestLogger())
	return req.WithContext(ctx)
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

func TestUsersHandler_LoginGuest_Success(t *testing.T) {
	service := &fakeUsersService{
		loginGuestUser: domain.User{
			ID:          "g1",
			Username:    "",
			DisplayName: "Аня",
			Roles:       []string{"USER"},
			IsGuest:     true,
		},
		loginGuestTokens: core_service_tokens.TokenPair{
			AccessToken:  "acc-token",
			RefreshToken: "ref-token",
		},
	}
	handler := NewUsersHandler(service, nil)

	req := newLoginGuestRequest(t, `{"displayName":"Аня"}`)
	rr := httptest.NewRecorder()

	handler.LoginGuest(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, 1, service.loginGuestCalls)
	require.Equal(t, "Аня", service.loginGuestName)

	var response map[string]any
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
	require.Equal(t, "g1", response["id"])
	require.Equal(t, "", response["username"])
	require.Equal(t, "Аня", response["displayName"])
	require.Equal(t, "acc-token", response["token"])
	require.Equal(t, []any{"USER"}, response["roles"])
	require.Equal(t, true, response["isGuest"])

	cookie := findCookie(rr.Result().Cookies(), "refreshToken")
	require.NotNil(t, cookie)
	require.Equal(t, "ref-token", cookie.Value)
	require.Equal(t, "/api/auth", cookie.Path)
	require.True(t, cookie.HttpOnly)
}

func TestUsersHandler_LoginGuest_EmptyName(t *testing.T) {
	service := &fakeUsersService{}
	handler := NewUsersHandler(service, nil)

	req := newLoginGuestRequest(t, `{"displayName":""}`)
	rr := httptest.NewRecorder()

	handler.LoginGuest(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)
	require.Equal(t, 0, service.loginGuestCalls)
}

func TestUsersHandler_Routes_HasGuest(t *testing.T) {
	handler := NewUsersHandler(&fakeUsersService{}, nil)

	found := false
	for _, route := range handler.Routes() {
		if route.Method == http.MethodPost && route.Path == "/auth/guest" {
			found = true
			require.NotNil(t, route.Handler)
			require.Empty(t, route.Middleware)
		}
		require.False(t, route.Method == http.MethodDelete && route.Path == "/users/{id}")
	}
	require.True(t, found)
}

func TestUsersHandler_LoginUser_GuestFlagFalse(t *testing.T) {
	service := &fakeUsersService{
		loginUserUser: domain.User{
			ID:          "u1",
			Username:    "ivan",
			DisplayName: "Иван",
			Roles:       []string{"USER"},
			IsGuest:     false,
		},
		loginUserTokens: core_service_tokens.TokenPair{
			AccessToken:  "acc-token",
			RefreshToken: "ref-token",
		},
	}
	handler := NewUsersHandler(service, nil)

	req, err := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"username":"ivan","password":"secret"}`))
	require.NoError(t, err)
	req = req.WithContext(core_logger.ToContext(req.Context(), newTestLogger()))

	rr := httptest.NewRecorder()
	handler.LoginUser(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, 1, service.loginUserCalls)

	var response map[string]any
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
	require.Contains(t, response, "isGuest")
	require.Equal(t, false, response["isGuest"])
	require.Equal(t, []any{"USER"}, response["roles"])
	require.Equal(t, "u1", response["id"])
}

func TestUsersHandler_RefreshTokens_Guest(t *testing.T) {
	service := &fakeUsersService{
		refreshUser: domain.User{
			ID:          "g1",
			Username:    "",
			DisplayName: "Аня",
			Roles:       []string{"USER"},
			IsGuest:     true,
		},
		refreshTokens: core_service_tokens.TokenPair{
			AccessToken:  "acc-token",
			RefreshToken: "new-ref-token",
		},
	}
	handler := NewUsersHandler(service, nil)

	req, err := http.NewRequest(http.MethodGet, "/auth/refresh", nil)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{Name: "refreshToken", Value: "ref-token"})
	req = req.WithContext(core_logger.ToContext(req.Context(), newTestLogger()))

	rr := httptest.NewRecorder()

	handler.RefreshTokens(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)
	require.Equal(t, 1, service.refreshCalls)
	require.Equal(t, "ref-token", service.refreshToken)

	var response map[string]any
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &response))
	require.Equal(t, "g1", response["id"])
	require.Equal(t, "", response["username"])
	require.Equal(t, "acc-token", response["token"])
	require.Equal(t, []any{"USER"}, response["roles"])
	require.Equal(t, true, response["isGuest"])

	cookie := findCookie(rr.Result().Cookies(), "refreshToken")
	require.NotNil(t, cookie)
	require.Equal(t, "new-ref-token", cookie.Value)
}
