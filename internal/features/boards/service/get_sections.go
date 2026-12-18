package boards_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *BoardsService) GetSections(ctx context.Context, boardId string) ([]domain.Section, error) {

	sections, err := s.sectionsRepository.GetSectionsByBoardId(ctx, boardId)
	if err != nil {
		return []domain.Section{}, fmt.Errorf("get sections: %w", err)
	}

	return sections, nil
}
