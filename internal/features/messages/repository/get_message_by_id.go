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

	query := `
	SELECT id, text, author_id, created_at, updated_at, pinned_at, section_id
	FROM messages
	WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, messageId)

	var messageDomain domain.Message

	err := row.Scan(
		&messageDomain.ID,
		&messageDomain.Text,
		&messageDomain.AuthorID,
		&messageDomain.CreatedAt,
		&messageDomain.UpdatedAt,
		&messageDomain.PinnedAt,
		&messageDomain.SectionID,
	)

	if err != nil {
		return domain.Message{}, core_errors.FromPG(fmt.Errorf("message with id=%s: %w", messageId, err))
	}

	return messageDomain, nil
}
