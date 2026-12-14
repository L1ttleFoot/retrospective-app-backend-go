package sections_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
)

func (s *SectionsService) CreateSections(ctx context.Context, sections []domain.Section, userId string) ([]domain.Section, error) {

	checkedBoards := make(map[string]struct{}, len(sections))

	for _, section := range sections {
		if _, checked := checkedBoards[section.BoardID]; checked {
			continue
		}

		ownerId, err := s.sectionsRepository.GetBoardOwnerId(ctx, section.BoardID)
		if err != nil {
			return nil, fmt.Errorf("get board owner: %w", err)
		}

		if ownerId != userId {
			return nil, fmt.Errorf("%w: нельзя создавать секции в чужой доске", core_errors.ErrForbidden)
		}

		checkedBoards[section.BoardID] = struct{}{}
	}

	domainSections, err := s.sectionsRepository.CreateSections(ctx, sections)
	if err != nil {
		return []domain.Section{}, fmt.Errorf("create sections %w", err)
	}

	return domainSections, nil
}
