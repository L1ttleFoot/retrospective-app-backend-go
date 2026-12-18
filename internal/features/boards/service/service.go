package boards_service

import (
	"context"
	"golang-clean-server/internal/core/domain"
)

type BoardsService struct {
	boardsRepository   BoardsRepository
	sectionsRepository SectionsRepository
	unitOfWork         UnitOfWork
	eventBroadcaster   EventBroadcaster
}

type EventBroadcaster interface {
	Publish(boardID, eventType string, payload any) error
}

type Repositories struct {
	Boards   BoardsRepository
	Sections SectionsRepository
}

type UnitOfWork interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, repos Repositories) error) error
}

type SectionsRepository interface {
	GetSectionsByBoardId(ctx context.Context, boardID string) ([]domain.Section, error)
	EditSections(ctx context.Context, sections []domain.Section) ([]domain.Section, error)
	DeleteSections(ctx context.Context, sections []domain.Section) error
}

type BoardsRepository interface {
	CreateBoard(ctx context.Context, board domain.Board) (domain.Board, error)
	GetBoardsByOwnerId(ctx context.Context, ownerId string) ([]domain.Board, error)
	GetBoardById(ctx context.Context, boardId string) (domain.Board, error)
	DeleteBoard(ctx context.Context, boardId string) error
	GetBoardOwnerId(ctx context.Context, boardId string) (string, error)
	LockBoard(ctx context.Context, boardId string) error
	UnlockBoard(ctx context.Context, boardId string) error
	EditBoard(ctx context.Context, board domain.Board) error
}

func NewBoardsService(
	boardsRepository BoardsRepository,
	sectionsRepository SectionsRepository,
	unitOfWork UnitOfWork,
	eventBroadcaster EventBroadcaster,
) *BoardsService {
	return &BoardsService{
		boardsRepository:   boardsRepository,
		sectionsRepository: sectionsRepository,
		unitOfWork:         unitOfWork,
		eventBroadcaster:   eventBroadcaster,
	}
}
