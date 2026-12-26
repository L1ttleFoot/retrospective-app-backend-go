package users_transport

import (
	"context"
	"golang-clean-server/internal/core/domain"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_middleware "golang-clean-server/internal/core/transport/middleware"
	core_server "golang-clean-server/internal/core/transport/server"
	"net/http"
)

type UsersHandler struct {
	usersService UsersService
	tokenManager core_service_tokens.TokenManager
}

type UsersService interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	PatchUser(ctx context.Context, id string, user domain.UserPatch) (domain.User, error)
	DeleteUser(ctx context.Context, userId string) error
	LoginUser(ctx context.Context, user domain.User) (domain.User, core_service_tokens.TokenPair, error)
	RefreshTokens(ctx context.Context, refreshToken string) (domain.User, core_service_tokens.TokenPair, error)
	LoginWithTelegram(ctx context.Context, idToken string) (domain.User, core_service_tokens.TokenPair, error)
	LoginGuest(ctx context.Context, displayName string) (domain.User, core_service_tokens.TokenPair, error)
}

func NewUsersHandler(
	usersService UsersService,
	tokenManager core_service_tokens.TokenManager,
) *UsersHandler {
	return &UsersHandler{usersService: usersService, tokenManager: tokenManager}
}

func (h *UsersHandler) Routes() []core_server.Route {
	return []core_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/register",
			Handler: h.CreateUser,
		},
		/* {
			Method:  http.MethodDelete,
			Path:    "/users/{id}",
			Handler: h.DeleteUser,
		}, */
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: h.LoginUser,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users",
			Handler: h.PatchUser,
			Middleware: []core_middleware.Middleware{
				core_middleware.Auth(h.tokenManager, false),
				core_middleware.RequireNonGuest(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/auth/refresh",
			Handler: h.RefreshTokens,
		},
		{
			Method:  http.MethodGet,
			Path:    "/auth/logout",
			Handler: h.LogoutUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/telegram",
			Handler: h.TelegramLoginUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/guest",
			Handler: h.LoginGuest,
		},
	}
}
