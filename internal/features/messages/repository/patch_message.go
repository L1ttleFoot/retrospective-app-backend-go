package messages_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *MessagesRepository) PatchMessage(ctx context.Context, message domain.Message) (domain.Message, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	UPDATE messages
	SET text=$1, section_id=$2
	WHERE id=$3
	RETURNING id, text, author_id, created_at, updated_at, pinned_at, section_id
	`

	row := r.pool.QueryRow(ctx, query, message.Text, message.SectionID, message.ID)

	var messageDomain domain.Message

	if err := row.Scan(
		&messageDomain.ID,
		&messageDomain.Text,
		&messageDomain.AuthorID,
		&messageDomain.CreatedAt,
		&messageDomain.UpdatedAt,
		&messageDomain.PinnedAt,
		&messageDomain.SectionID,
	); err != nil {
		return domain.Message{}, core_errors.FromPG(fmt.Errorf("scan error: %w", err))
	}

	return messageDomain, nil
}
