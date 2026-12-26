package admin_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *AdminService) GetReactions(ctx context.Context, userId string) ([]domain.Reaction, error) {

	if err := s.GetPermission(ctx, userId); err != nil {
		return nil, err
	}

	reactionDomains, err := s.adminRepository.GetReactions(ctx)
	if err != nil {
		return nil, fmt.Errorf("get reactions: %w", err)
	}

	return reactionDomains, nil
}
