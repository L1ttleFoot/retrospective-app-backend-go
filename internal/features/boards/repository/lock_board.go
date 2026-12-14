package boards_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *BoardsRepository) LockBoard(ctx context.Context, boardId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	UPDATE boards
	SET is_locked=TRUE
	WHERE id=$1
	RETURNING owner_id
	`

	var ownerId string

	if err := r.pool.QueryRow(ctx, query, boardId).Scan(&ownerId); err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to lock board: %w", err))
	}

	r.invalidateBoardsCache(ctx, ownerId)

	return nil
}

func (r *BoardsRepository) UnlockBoard(ctx context.Context, boardId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	UPDATE boards
	SET is_locked=FALSE
	WHERE id=$1
	RETURNING owner_id
	`

	var ownerId string

	if err := r.pool.QueryRow(ctx, query, boardId).Scan(&ownerId); err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to unlock board: %w", err))
	}

	r.invalidateBoardsCache(ctx, ownerId)

	return nil
}

// список досок кэшируется вместе с is_locked, поэтому после блокировки его надо сбросить
func (r *BoardsRepository) invalidateBoardsCache(ctx context.Context, ownerId string) {
	_ = r.cache.Delete(ctx, fmt.Sprintf("board:owner:%s", ownerId))
}
