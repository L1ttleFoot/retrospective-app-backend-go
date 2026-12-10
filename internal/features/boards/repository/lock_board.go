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

	rows, err := r.q.LockBoard(ctx, boardId)

	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to lock board: %w", err))
	}

	if rows == 0 {
		return fmt.Errorf("board with id %s not found: %w", boardId, core_errors.ErrNotFound)
	}

	return nil
}

func (r *BoardsRepository) UnlockBoard(ctx context.Context, boardId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := r.q.UnlockBoard(ctx, boardId)

	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to unlock board: %w", err))
	}

	if rows == 0 {
		return fmt.Errorf("board with id %s not found: %w", boardId, core_errors.ErrNotFound)
	}

	return nil
}
