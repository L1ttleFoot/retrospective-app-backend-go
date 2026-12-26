package admin_transport

import (
	"context"
	"golang-clean-server/internal/core/domain"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_middleware "golang-clean-server/internal/core/transport/middleware"
	core_server "golang-clean-server/internal/core/transport/server"
	"net/http"
)

type AdminHandler struct {
	adminService AdminService
	tokenManager core_service_tokens.TokenManager
}

type AdminService interface {
	GetUsers(ctx context.Context, userId string) ([]domain.User, error)
	CreateRole(ctx context.Context, role domain.Role, userId string) error
	GetRoles(ctx context.Context, userId string) ([]domain.Role, error)
	GetReactions(ctx context.Context, userId string) ([]domain.Reaction, error)
	CreateReaction(ctx context.Context, reaction domain.Reaction, userId string) error
}

func NewAdminHandler(
	adminService AdminService,
	tokenManager core_service_tokens.TokenManager,
) *AdminHandler {
	return &AdminHandler{
		adminService: adminService,
		tokenManager: tokenManager,
	}
}

func (h *AdminHandler) Routes() []core_server.Route {
	return []core_server.Route{
		{
			Method:     http.MethodGet,
			Path:       "/admin/users",
			Handler:    h.GetUsers,
			Middleware: []core_middleware.Middleware{core_middleware.Auth(h.tokenManager, false)},
		},
		{
			Method:     http.MethodGet,
			Path:       "/admin/roles",
			Handler:    h.GetRoles,
			Middleware: []core_middleware.Middleware{core_middleware.Auth(h.tokenManager, false)},
		},
		{
			Method:     http.MethodPost,
			Path:       "/admin/reactions",
			Handler:    h.CreateReaction,
			Middleware: []core_middleware.Middleware{core_middleware.Auth(h.tokenManager, false)},
		},
		{
			Method:     http.MethodGet,
			Path:       "/admin/reactions",
			Handler:    h.GetReactions,
			Middleware: []core_middleware.Middleware{core_middleware.Auth(h.tokenManager, false)},
		},
	}
}
