package boards_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"time"
)

func (s *BoardsService) EditBoard(
	ctx context.Context,
	boardId string,
	userId string,
	title string,
	sections []domain.Section,
) (domain.Board, []domain.Section, error) {

	var outBoard domain.Board
	var outSections []domain.Section

	err := s.unitOfWork.WithinTx(ctx, func(ctx context.Context, repos Repositories) error {
		board, err := repos.Boards.GetBoardById(ctx, boardId)
		if err != nil {
			return fmt.Errorf("get board: %w", err)
		}
		if board.OwnerID != userId {
			return fmt.Errorf("edit board: %w", core_errors.ErrForbidden)
		}
		if board.IsLocked {
			return fmt.Errorf("edit board: доска заблокирована: %w", core_errors.ErrConflict)
		}
		if err := board.Rename(title); err != nil {
			return fmt.Errorf("rename board: %w", err)
		}

		existing, err := repos.Sections.GetSectionsByBoardId(ctx, boardId)
		if err != nil {
			return fmt.Errorf("get sections: %w", err)
		}
		existingByID := make(map[string]domain.Section, len(existing))
		for _, s := range existing {
			existingByID[s.ID] = s
		}

		kept := make(map[string]struct{}, len(sections))
		toSave := make([]domain.Section, 0, len(sections))

		for _, in := range sections {
			if in.ID == "" {
				newSection := domain.NewSection("", in.Title, in.Color, board.ID, time.Time{})
				if err := newSection.Validate(); err != nil {
					return fmt.Errorf("new section: %w", err)
				}
				toSave = append(toSave, newSection)
				continue
			}

			cur, ok := existingByID[in.ID]
			if !ok {
				return fmt.Errorf("edit board: unknown section %s: %w", in.ID, core_errors.ErrInvalidArgument)
			}
			if _, dup := kept[in.ID]; dup {
				return fmt.Errorf("edit board: duplicate section %s: %w", in.ID, core_errors.ErrInvalidArgument)
			}
			kept[in.ID] = struct{}{}
			if err := cur.Update(in.Title, in.Color); err != nil {
				return fmt.Errorf("update section: %w", err)
			}
			toSave = append(toSave, cur)
		}

		toDelete := make([]domain.Section, 0)
		for _, cur := range existing {
			if _, ok := kept[cur.ID]; !ok {
				toDelete = append(toDelete, cur)
			}
		}

		saved, err := repos.Sections.EditSections(ctx, toSave)
		if err != nil {
			return fmt.Errorf("save sections: %w", err)
		}
		if err := repos.Sections.DeleteSections(ctx, toDelete); err != nil {
			return fmt.Errorf("delete sections: %w", err)
		}
		if err := repos.Boards.EditBoard(ctx, board); err != nil {
			return fmt.Errorf("save board: %w", err)
		}

		outBoard = board
		outSections = saved
		return nil
	})

	if err != nil {
		return domain.Board{}, nil, err
	}

	s.publishBoardEvent(boardId, "board.updated")

	return outBoard, outSections, nil
}
