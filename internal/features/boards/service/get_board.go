package boards_service

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
)

func (s *BoardsService) GetBoard(ctx context.Context, boardId string) (domain.Board, error) {

	board, err := s.boardsRepository.GetBoardById(ctx, boardId)
	if err != nil {
		return domain.Board{}, fmt.Errorf("get board: %w", err)
	}

	return board, nil
}
