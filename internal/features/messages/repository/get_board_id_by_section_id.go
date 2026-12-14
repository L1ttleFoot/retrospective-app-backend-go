package messages_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *MessagesRepository) GetBoardIdBySectionId(ctx context.Context, sectionId string) (string, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	boardId, err := r.q.GetBoardIdBySectionId(ctx, sectionId)
	if err != nil {
		return "", core_errors.FromPG(fmt.Errorf("get board id by section id: %w", err))
	}

	return boardId, nil
}
