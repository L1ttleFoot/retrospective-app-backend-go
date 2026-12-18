package sections_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *SectionsRepository) DeleteSections(ctx context.Context, sections []domain.Section) error {

	if len(sections) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	query := `
		DELETE FROM sections
		WHERE id = $1 AND board_id = $2
	`

	batch := &pgx.Batch{}
	for _, s := range sections {
		batch.Queue(query, s.ID, s.BoardID)
	}

	br := r.pool.SendBatch(ctx, batch)
	for i := range sections {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return core_errors.FromPG(fmt.Errorf("delete section at index %d: %w", i, err))
		}
	}

	if err := br.Close(); err != nil {
		return fmt.Errorf("close delete sections batch: %w", err)
	}
	return nil
}
