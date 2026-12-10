package messages_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *MessagesRepository) IsSectionLocked(ctx context.Context, sectionId string) (bool, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	locked, err := r.q.IsSectionLocked(ctx, sectionId)
	if err != nil {
		return false, core_errors.FromPG(fmt.Errorf("is section locked: %w", err))
	}

	return locked, nil
}
