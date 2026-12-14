package templates_repository

import (
	"context"
	"fmt"
	db "golang-clean-server/db"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *TemplatesRepository) DeleteTemplate(ctx context.Context, templateId string, authorId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := r.q.DeleteTemplate(ctx, db.DeleteTemplateParams{
		ID:       templateId,
		AuthorID: authorId,
	})
	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to delete template: %w", err))
	}

	if rows == 0 {
		return fmt.Errorf("template with id %s not found: %w", templateId, core_errors.ErrNotFound)
	}

	return nil
}
