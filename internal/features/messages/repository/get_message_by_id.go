package messages_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *MessagesRepository) GetMessageById(ctx context.Context, messageId string) (domain.Message, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	row, err := r.q.GetMessageById(ctx, messageId)
	if err != nil {
		return domain.Message{}, core_errors.FromPG(fmt.Errorf("message with id=%s: %w", messageId, err))
	}

	return domain.NewMessage(
		row.ID,
		row.Text,
		row.AuthorID,
		row.CreatedAt,
		row.UpdatedAt,
		row.PinnedAt,
		row.SectionID,
	), nil
}
