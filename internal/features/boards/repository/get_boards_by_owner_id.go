package boards_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

func (r *BoardsRepository) GetBoardsByOwnerId(ctx context.Context, ownerId string) ([]domain.Board, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var boardDomains []domain.Board

	rows, err := r.q.GetBoardsByOwnerId(ctx, ownerId)
	if err != nil {
		return []domain.Board{}, fmt.Errorf("pool error: %w", err)
	}

	boardDomains = make([]domain.Board, 0, len(rows))

	for _, row := range rows {
		boardDomains = append(boardDomains, domain.Board{
			ID:        row.ID,
			Title:     row.Title,
			OwnerID:   row.OwnerID,
			CreatedAt: row.CreatedAt,
			IsLocked:  row.IsLocked,
		})
	}

	return boardDomains, nil
}
