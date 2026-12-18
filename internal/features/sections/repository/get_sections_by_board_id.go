package sections_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

func (r *SectionsRepository) GetSectionsByBoardId(ctx context.Context, boardId string) ([]domain.Section, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := r.q.GetSectionsByBoardId(ctx, boardId)
	if err != nil {
		return []domain.Section{}, fmt.Errorf("get sections by board id: %w", err)
	}

	domainSections := make([]domain.Section, 0, len(rows))

	for _, row := range rows {
		domainSections = append(domainSections, domain.NewSection(row.ID, row.Title, row.Color, row.BoardID, row.CreatedAt))
	}

	return domainSections, nil
}
