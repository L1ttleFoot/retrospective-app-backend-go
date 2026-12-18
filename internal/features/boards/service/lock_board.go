package boards_service

import (
	"context"
	"fmt"
	core_errors "golang-clean-server/internal/core/errors"
)

func (s *BoardsService) LockBoard(ctx context.Context, boardId string, userId string) error {

	ownerId, err := s.boardsRepository.GetBoardOwnerId(ctx, boardId)
	if err != nil {
		return fmt.Errorf("get board owner: %w", err)
	}

	if ownerId != userId {
		return fmt.Errorf("lock board: %w", core_errors.ErrForbidden)
	}

	if err := s.boardsRepository.LockBoard(ctx, boardId); err != nil {
		return fmt.Errorf("lock board: %w", err)
	}

	s.publishBoardEvent(boardId, "board.updated")

	return nil
}

func (s *BoardsService) UnlockBoard(ctx context.Context, boardId string, userId string) error {

	ownerId, err := s.boardsRepository.GetBoardOwnerId(ctx, boardId)
	if err != nil {
		return fmt.Errorf("get board owner: %w", err)
	}

	if ownerId != userId {
		return fmt.Errorf("unlock board: %w", core_errors.ErrForbidden)
	}

	if err := s.boardsRepository.UnlockBoard(ctx, boardId); err != nil {
		return fmt.Errorf("unlock board: %w", err)
	}

	s.publishBoardEvent(boardId, "board.updated")

	return nil
}
