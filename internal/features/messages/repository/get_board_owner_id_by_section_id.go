package messages_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *MessagesRepository) GetBoardOwnerIdBySectionId(ctx context.Context, sectionId string) (string, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	ownerId, err := r.q.GetBoardOwnerIdBySectionId(ctx, sectionId)
	if err != nil {
		return "", core_errors.FromPG(fmt.Errorf("get board owner by section id: %w", err))
	}

	return ownerId, nil
}
