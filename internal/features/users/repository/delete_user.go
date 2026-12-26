package users_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *UsersRepository) DeleteUser(ctx context.Context, userId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	DELETE FROM users
	WHERE id=$1;
	`

	cmdTag, err := r.pool.Exec(ctx, query, userId)

	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to delete user: %w", err))
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user with id %s not found: %w", userId, core_errors.ErrNotFound)
	}
	return nil
}
