package admin_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *AdminService) CreateRole(ctx context.Context, role domain.Role, userId string) error {

	if err := s.GetPermission(ctx, userId); err != nil {
		return err
	}

	if err := s.adminRepository.CreateRole(ctx, role); err != nil {
		return fmt.Errorf("create role: %w", err)
	}

	return nil
}
