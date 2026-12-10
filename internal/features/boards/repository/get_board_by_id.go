package boards_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *BoardsRepository) GetBoardById(ctx context.Context, boardId string) (domain.Board, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	row, err := r.q.GetBoardById(ctx, boardId)

	if err != nil {
		return domain.Board{}, core_errors.FromPG(fmt.Errorf("board with id %s: %w", boardId, err))
	}

	board := domain.Board{
		ID:        row.ID,
		Title:     row.Title,
		OwnerID:   row.OwnerID,
		CreatedAt: row.CreatedAt,
		IsLocked:  row.IsLocked,
	}

	return board, nil
}
