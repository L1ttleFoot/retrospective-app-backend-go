package templates_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *TemplatesRepository) CreateTemplate(ctx context.Context, template domain.Template) (domain.Template, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Template{}, fmt.Errorf("create template tx: %w", err)
	}
	defer tx.Rollback(ctx)

	queryTemplates := `
	INSERT INTO templates (title, author_id)
	VALUES ($1,$2)
	RETURNING id, created_at
	`

	row := tx.QueryRow(ctx, queryTemplates, template.Title, template.AuthorID)
	if err := row.Scan(&template.ID, &template.CreatedAt); err != nil {
		return domain.Template{}, core_errors.FromPG(fmt.Errorf("template scan error: %w", err))
	}

	batch := &pgx.Batch{}

	querySections := `
	INSERT INTO templates_sections (title, color, template_id)
	VALUES ($1, $2, $3)
	RETURNING id
	`

	for _, s := range template.Sections {
		batch.Queue(querySections, s.Title, s.Color, template.ID)
	}

	br := tx.SendBatch(ctx, batch)

	for i := range template.Sections {
		if err := br.QueryRow().Scan(&template.Sections[i].ID); err != nil {
			br.Close()
			return domain.Template{}, core_errors.FromPG(fmt.Errorf("section[%d] scan error: %w", i, err))
		}

	}

	if err := br.Close(); err != nil {
		return domain.Template{}, core_errors.FromPG(fmt.Errorf("batch close: %w", err))
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Template{}, fmt.Errorf("commit tx: %w", err)
	}

	return template, nil
}
