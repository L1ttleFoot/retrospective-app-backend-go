package sections_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *SectionsRepository) CreateSections(ctx context.Context, sections []domain.Section) ([]domain.Section, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("create sections tx: %w", err)
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}

	query := `
	INSERT INTO sections (title, color, board_id)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	for _, s := range sections {
		batch.Queue(query, s.Title, s.Color, s.BoardID)
	}

	br := tx.SendBatch(ctx, batch)

	domainSections := make([]domain.Section, 0, len(sections))

	for i, v := range sections {

		var s domain.Section

		err := br.QueryRow().Scan(&s.ID, &s.CreatedAt)
		if err != nil {
			br.Close()
			return nil, core_errors.FromPG(fmt.Errorf("scan section at index %d: %w", i, err))
		}

		domainSections = append(domainSections, domain.NewSection(s.ID, v.Title, v.Color, s.BoardID, s.CreatedAt))
	}

	if err := br.Close(); err != nil {
		return nil, fmt.Errorf("close sections batch: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit sections tx: %w", err)
	}

	return domainSections, nil
}
