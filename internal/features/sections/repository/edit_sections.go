package sections_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *SectionsRepository) EditSections(ctx context.Context, sections []domain.Section) ([]domain.Section, error) {
	if len(sections) == 0 {
		return []domain.Section{}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	insertQuery := `
		INSERT INTO sections (title, color, board_id)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`
	updateQuery := `
		UPDATE sections
		SET title=$3, color=$4, updated_at=clock_timestamp()
		WHERE id=$1 AND board_id=$2
		RETURNING id, created_at
	`

	batch := &pgx.Batch{}
	for _, s := range sections {
		if s.ID == "" {
			batch.Queue(insertQuery, s.Title, s.Color, s.BoardID)
		} else {
			batch.Queue(updateQuery, s.ID, s.BoardID, s.Title, s.Color)
		}
	}

	br := r.pool.SendBatch(ctx, batch)
	result := make([]domain.Section, len(sections))

	for i, s := range sections {
		var id string
		var createdAt time.Time
		if err := br.QueryRow().Scan(&id, &createdAt); err != nil {
			br.Close()
			return nil, core_errors.FromPG(fmt.Errorf("edit section at index %d: %w", i, err))
		}
		result[i] = domain.Section{ID: id, Title: s.Title, Color: s.Color, BoardID: s.BoardID, CreatedAt: createdAt}
	}

	if err := br.Close(); err != nil {
		return nil, fmt.Errorf("close edit sections batch: %w", err)
	}

	return result, nil

}
