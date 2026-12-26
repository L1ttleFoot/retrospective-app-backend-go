package admin_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *AdminService) GetRoles(ctx context.Context, userId string) ([]domain.Role, error) {

	if err := s.GetPermission(ctx, userId); err != nil {
		return nil, err
	}

	roleDomains, err := s.adminRepository.GetRoles(ctx)

	if err != nil {
		return nil, fmt.Errorf("get roles: %w", err)
	}

	return roleDomains, nil
}
