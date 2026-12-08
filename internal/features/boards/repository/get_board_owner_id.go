package boards_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *BoardsRepository) GetBoardOwnerId(ctx context.Context, boardId string) (string, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	SELECT owner_id
	FROM boards
	WHERE id=$1;
	`

	var ownerId string

	err := r.pool.QueryRow(ctx, query, boardId).Scan(&ownerId)
	if err != nil {
		return "", core_errors.FromPG(fmt.Errorf("board with id %s: %w", boardId, err))
	}

	return ownerId, nil
}
