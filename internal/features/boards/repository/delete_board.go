package boards_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *BoardsRepository) DeleteBoard(ctx context.Context, boardId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	DELETE FROM boards
	WHERE id=$1
	RETURNING owner_id;
	`

	var ownerId string

	err := r.pool.QueryRow(ctx, query, boardId).Scan(&ownerId)

	if err != nil {
		return core_errors.FromPG(fmt.Errorf("board with id %s: %w", boardId, err))
	}

	cacheKey := fmt.Sprintf("board:owner:%s", ownerId)
	if err := r.cache.Delete(ctx, cacheKey); err != nil {
		return fmt.Errorf("failed to delete board from cache: %w", err)
	}

	return nil
}
