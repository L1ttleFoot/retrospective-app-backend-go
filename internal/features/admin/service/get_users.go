package admin_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *AdminService) GetUsers(ctx context.Context, userId string) ([]domain.User, error) {

	if err := s.GetPermission(ctx, userId); err != nil {
		return nil, err
	}

	userDomains, err := s.adminRepository.GetUsers(ctx)

	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}

	return userDomains, nil
}
