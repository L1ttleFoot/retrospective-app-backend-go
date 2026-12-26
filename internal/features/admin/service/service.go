package admin_service

import (
	"context"
	"golang-clean-server/internal/core/domain"
)

type AdminService struct {
	adminRepository AdminRepository
}

type AdminRepository interface {
	GetUsers(ctx context.Context) ([]domain.User, error)
	CreateRole(ctx context.Context, role domain.Role) error
	GetRoles(ctx context.Context) ([]domain.Role, error)
	CreateReaction(ctx context.Context, reaction domain.Reaction) error
	GetReactions(ctx context.Context) ([]domain.Reaction, error)
	GetUserRoles(ctx context.Context, userId string) ([]string, error)
}

func NewAdminService(adminRepository AdminRepository) *AdminService {
	return &AdminService{
		adminRepository: adminRepository,
	}
}
