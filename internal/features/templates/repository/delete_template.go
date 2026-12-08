package templates_repository

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (r *TemplatesRepository) DeleteTemplate(ctx context.Context, templateId string) error {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
	DELETE FROM templates
	WHERE id=$1
	`

	cmdTag, err := r.pool.Exec(ctx, query, templateId)
	if err != nil {
		return core_errors.FromPG(fmt.Errorf("failed to delete template: %w", err))
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("template with id %s not found: %w", templateId, core_errors.ErrNotFound)
	}

	return nil
}
