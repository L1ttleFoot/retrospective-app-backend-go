package admin_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *AdminService) CreateReaction(ctx context.Context, reaction domain.Reaction, userId string) error {

	if err := s.GetPermission(ctx, userId); err != nil {
		return err
	}

	if err := s.adminRepository.CreateReaction(ctx, reaction); err != nil {
		return fmt.Errorf("create reaction: %w", err)
	}

	return nil
}
