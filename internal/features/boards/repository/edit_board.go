package boards_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *BoardsRepository) EditBoard(ctx context.Context, board domain.Board) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		UPDATE boards
		SET title=$2, updated_at=clock_timestamp()
		WHERE id=$1
	`

	cmdTag, err := r.pool.Exec(ctx, query, board.ID, board.Title)
	if err != nil {
		return core_errors.FromPG(fmt.Errorf("board with id %s: %w", board.ID, err))
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("board with id %s not found: %w", board.ID, core_errors.ErrNotFound)
	}

	return nil
}
