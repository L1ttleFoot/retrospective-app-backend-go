package admin_service

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"slices"
)

func (s *AdminService) GetPermission(ctx context.Context, userId string) error {

	roles, err := s.adminRepository.GetUserRoles(ctx, userId)
	if err != nil {
		return fmt.Errorf("get user roles: %w", err)
	}

	if !slices.Contains(roles, "ADMIN") {
		return fmt.Errorf("%w: доступ запрещен", core_errors.ErrForbidden)
	}

	return nil
}
