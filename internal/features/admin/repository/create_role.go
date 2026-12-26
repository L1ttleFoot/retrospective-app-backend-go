package admin_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *AdminRepository) CreateRole(ctx context.Context, role domain.Role) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		INSERT INTO roles (role)
		VALUES ($1)
	`

	_, err := r.pool.Exec(ctx, query, role.Role)
	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to create role: %w", err))
	}

	return nil
}
