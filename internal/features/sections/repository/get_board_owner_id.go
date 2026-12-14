package sections_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *SectionsRepository) GetBoardOwnerId(ctx context.Context, boardId string) (string, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	ownerId, err := r.q.GetBoardOwnerId(ctx, boardId)
	if err != nil {
		return "", core_errors.FromPG(fmt.Errorf("get board owner: %w", err))
	}

	return ownerId, nil
}
