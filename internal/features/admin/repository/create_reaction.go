package admin_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *AdminRepository) CreateReaction(ctx context.Context, reaction domain.Reaction) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		INSERT INTO reactions (name,char)
		VALUES ($1,$2)
	`

	_, err := r.pool.Exec(ctx, query, reaction.Name, reaction.Char)
	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to create reaction: %w", err))
	}

	return nil
}
