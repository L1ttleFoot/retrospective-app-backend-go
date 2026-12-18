package boards_service

import (
	"context"
	"errors"
	"fmt"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type mockBoardsRepository struct {
	boards map[string]domain.Board
	locked map[string]bool
}

func newMockBoardsRepository() *mockBoardsRepository {
	return &mockBoardsRepository{
		boards: make(map[string]domain.Board),
		locked: make(map[string]bool),
	}
}

func (b *mockBoardsRepository) CreateBoard(ctx context.Context, board domain.Board) (domain.Board, error) {
	if b.boards == nil {
		b.boards = make(map[string]domain.Board)
	}
	b.boards[board.ID] = board
	return board, nil
}

func (b *mockBoardsRepository) GetBoardsByOwnerId(ctx context.Context, ownerId string) ([]domain.Board, error) {
	var result []domain.Board
	for _, b := range b.boards {
		if b.OwnerID == ownerId {
			result = append(result, b)
		}
	}
	return result, nil
}

func (b *mockBoardsRepository) GetBoardById(ctx context.Context, boardId string) (domain.Board, error) {
	board, ok := b.boards[boardId]
	if !ok {
		return domain.Board{}, core_errors.ErrNotFound
	}

	return board, nil
}

func (b *mockBoardsRepository) DeleteBoard(ctx context.Context, boardId string) error {
	delete(b.boards, boardId)
	return nil
}

func (b *mockBoardsRepository) GetBoardOwnerId(ctx context.Context, boardId string) (string, error) {
	board, ok := b.boards[boardId]
	if !ok {
		return "", core_errors.ErrNotFound
	}
	return board.OwnerID, nil
}

func (b *mockBoardsRepository) LockBoard(ctx context.Context, boardId string) error {
	if _, ok := b.boards[boardId]; !ok {
		return core_errors.ErrNotFound
	}

	b.locked[boardId] = true

	return nil
}

func (b *mockBoardsRepository) UnlockBoard(ctx context.Context, boardId string) error {
	if _, ok := b.boards[boardId]; !ok {
		return core_errors.ErrNotFound
	}

	b.locked[boardId] = false

	return nil
}

func (b *mockBoardsRepository) EditBoard(ctx context.Context, board domain.Board) error {
	if _, ok := b.boards[board.ID]; !ok {
		return core_errors.ErrNotFound
	}

	b.boards[board.ID] = board

	return nil
}

type mockSectionsRepository struct {
	sections    map[string]domain.Section
	editCalls   int
	deleteCalls int
	seq         int
	errOnEdit   error
}

func newMockSectionsRepository() *mockSectionsRepository {
	return &mockSectionsRepository{
		sections: make(map[string]domain.Section),
	}
}

func (m *mockSectionsRepository) GetSectionsByBoardId(ctx context.Context, boardId string) ([]domain.Section, error) {
	var result []domain.Section
	for _, s := range m.sections {
		if s.BoardID == boardId {
			result = append(result, s)
		}
	}
	return result, nil
}

func (m *mockSectionsRepository) EditSections(ctx context.Context, sections []domain.Section) ([]domain.Section, error) {
	if len(sections) == 0 {
		return []domain.Section{}, nil
	}

	m.editCalls++

	if m.errOnEdit != nil {
		return nil, m.errOnEdit
	}

	result := make([]domain.Section, len(sections))
	for i, s := range sections {
		if s.ID == "" {
			m.seq++
			s.ID = fmt.Sprintf("new-%d", m.seq)
		}
		m.sections[s.ID] = s
		result[i] = s
	}

	return result, nil
}

func (m *mockSectionsRepository) DeleteSections(ctx context.Context, sections []domain.Section) error {
	m.deleteCalls++

	for _, s := range sections {
		delete(m.sections, s.ID)
	}

	return nil
}

type mockUnitOfWork struct {
	boards   *mockBoardsRepository
	sections *mockSectionsRepository
	calls    int
}

func (u *mockUnitOfWork) WithinTx(ctx context.Context, fn func(ctx context.Context, repos Repositories) error) error {
	u.calls++
	return fn(ctx, Repositories{Boards: u.boards, Sections: u.sections})
}

type mockEventBroadcaster struct {
	events []string
}

func (m *mockEventBroadcaster) Publish(boardID, eventType string, payload any) error {
	m.events = append(m.events, eventType)
	return nil
}

func timeNow() time.Time {
	return time.Now()
}

func newTestService(boardsRepo BoardsRepository) *BoardsService {
	return NewBoardsService(boardsRepo, nil, nil, &mockEventBroadcaster{})
}

func TestBoardsService_CreateBoard(t *testing.T) {
	board := domain.NewBoard("1", "test board", "owner-1", timeNow())

	service := newTestService(&mockBoardsRepository{})

	result, err := service.CreateBoard(context.Background(), board)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "1", result.ID)
}

func TestBoardsService_CreateBoard_ValidationError(t *testing.T) {
	invalidBoard := domain.NewBoard("1", "", "owner-1", timeNow())

	service := newTestService(&mockBoardsRepository{})

	_, err := service.CreateBoard(context.Background(), invalidBoard)

	require.Error(t, err)
}

func TestBoardsService_DeleteBoard_Owner(t *testing.T) {
	mockRepo := newMockBoardsRepository()
	mockRepo.boards["1"] = domain.NewBoard("1", "title", "owner-1", timeNow())

	service := newTestService(mockRepo)

	err := service.DeleteBoard(context.Background(), "1", "owner-1")

	require.NoError(t, err)
	require.NotContains(t, mockRepo.boards, "1")
}

func TestBoardsService_DeleteBoard_NotOwner(t *testing.T) {
	mockRepo := newMockBoardsRepository()
	mockRepo.boards["1"] = domain.NewBoard("1", "title", "owner-1", timeNow())

	service := newTestService(mockRepo)

	err := service.DeleteBoard(context.Background(), "1", "intruder")

	require.ErrorIs(t, err, core_errors.ErrForbidden)
	require.Contains(t, mockRepo.boards, "1")
}

func TestBoardsService_DeleteBoard_NotFound(t *testing.T) {
	service := newTestService(newMockBoardsRepository())

	err := service.DeleteBoard(context.Background(), "missing", "owner-1")

	require.ErrorIs(t, err, core_errors.ErrNotFound)
}

func TestBoardsService_GetBoardsByOwnderId(t *testing.T) {
	mockRepo := newMockBoardsRepository()

	mockRepo.boards["1"] = domain.NewBoard("1", "test-title-1", "o1", timeNow())
	mockRepo.boards["2"] = domain.NewBoard("2", "test-title-2", "o1", timeNow())
	mockRepo.boards["3"] = domain.NewBoard("3", "test-title-3", "o2", timeNow())

	service := newTestService(mockRepo)

	result, err := service.GetBoardsByOwnerId(context.Background(), "o1")

	require.NoError(t, err)
	require.Equal(t, 2, len(result))
	require.Contains(t, []string{"test-title-1", "test-title-2"}, result[0].Title)
	require.Contains(t, []string{"test-title-1", "test-title-2"}, result[1].Title)
}

func TestBoardsService_GetBoard(t *testing.T) {
	mockRepo := newMockBoardsRepository()

	mockRepo.boards["1"] = domain.Board{ID: "1", Title: "board-title", OwnerID: "owner-1", CreatedAt: timeNow(), IsLocked: true}

	service := newTestService(mockRepo)

	board, err := service.GetBoard(context.Background(), "1")

	require.NoError(t, err)
	require.Equal(t, "board-title", board.Title)
	require.True(t, board.IsLocked)
}

func TestBoardsService_GetBoard_NotFound(t *testing.T) {
	mockRepo := newMockBoardsRepository()

	service := newTestService(mockRepo)

	board, err := service.GetBoard(context.Background(), "missing")

	require.ErrorIs(t, err, core_errors.ErrNotFound)
	require.Empty(t, board)
}

func TestBoardsService_GetSections(t *testing.T) {
	sectionsRepo := newMockSectionsRepository()

	sectionsRepo.sections["1"] = domain.NewSection("1", "test-title-1", "red", "1", timeNow())
	sectionsRepo.sections["2"] = domain.NewSection("2", "test-title-2", "green", "1", timeNow())
	sectionsRepo.sections["3"] = domain.NewSection("3", "test-title-3", "blue", "2", timeNow())

	service := NewBoardsService(newMockBoardsRepository(), sectionsRepo, nil, &mockEventBroadcaster{})

	result, err := service.GetSections(context.Background(), "1")

	require.NoError(t, err)
	require.Equal(t, 2, len(result))
	require.Contains(t, []string{"test-title-1", "test-title-2"}, result[0].Title)
	require.Contains(t, []string{"test-title-1", "test-title-2"}, result[1].Title)
}

func TestBoardsService_LockBoard_Owner(t *testing.T) {
	mockRepo := newMockBoardsRepository()
	mockRepo.boards["1"] = domain.NewBoard("1", "title", "owner-1", timeNow())

	service := newTestService(mockRepo)

	err := service.LockBoard(context.Background(), "1", "owner-1")

	require.NoError(t, err)
	require.True(t, mockRepo.locked["1"])
}

func TestBoardsService_LockBoard_NotOwner(t *testing.T) {
	mockRepo := newMockBoardsRepository()
	mockRepo.boards["1"] = domain.NewBoard("1", "title", "owner-1", timeNow())

	service := newTestService(mockRepo)

	err := service.LockBoard(context.Background(), "1", "intruder")

	require.ErrorIs(t, err, core_errors.ErrForbidden)
	require.False(t, mockRepo.locked["1"])
}

func TestBoardsService_LockBoard_NotFound(t *testing.T) {
	service := newTestService(newMockBoardsRepository())

	err := service.LockBoard(context.Background(), "missing", "owner-1")

	require.ErrorIs(t, err, core_errors.ErrNotFound)
}

func TestBoardsService_UnlockBoard_Owner(t *testing.T) {
	mockRepo := newMockBoardsRepository()
	mockRepo.boards["1"] = domain.NewBoard("1", "title", "owner-1", timeNow())
	mockRepo.locked["1"] = true

	service := newTestService(mockRepo)

	err := service.UnlockBoard(context.Background(), "1", "owner-1")

	require.NoError(t, err)
	require.False(t, mockRepo.locked["1"])
}

func TestBoardsService_UnlockBoard_NotOwner(t *testing.T) {
	mockRepo := newMockBoardsRepository()
	mockRepo.boards["1"] = domain.NewBoard("1", "title", "owner-1", timeNow())
	mockRepo.locked["1"] = true

	service := newTestService(mockRepo)

	err := service.UnlockBoard(context.Background(), "1", "intruder")

	require.ErrorIs(t, err, core_errors.ErrForbidden)
	require.True(t, mockRepo.locked["1"])
}

type editBoardEnv struct {
	boards      *mockBoardsRepository
	sections    *mockSectionsRepository
	uow         *mockUnitOfWork
	broadcaster *mockEventBroadcaster
	service     *BoardsService
}

func newEditBoardEnv(locked bool) *editBoardEnv {
	boardsRepo := newMockBoardsRepository()
	boardsRepo.boards["b1"] = domain.Board{
		ID:       "b1",
		Title:    "Старое имя",
		OwnerID:  "owner-1",
		IsLocked: locked,
	}

	sectionsRepo := newMockSectionsRepository()
	sectionsRepo.sections["s1"] = domain.NewSection("s1", "Плюсы", "green", "b1", timeNow())
	sectionsRepo.sections["s2"] = domain.NewSection("s2", "Минусы", "red", "b1", timeNow())

	uow := &mockUnitOfWork{boards: boardsRepo, sections: sectionsRepo}
	broadcaster := &mockEventBroadcaster{}

	return &editBoardEnv{
		boards:      boardsRepo,
		sections:    sectionsRepo,
		uow:         uow,
		broadcaster: broadcaster,
		service:     NewBoardsService(boardsRepo, sectionsRepo, uow, broadcaster),
	}
}

func TestBoardsService_EditBoard_UpdateInsertDelete(t *testing.T) {
	env := newEditBoardEnv(false)

	board, sections, err := env.service.EditBoard(
		context.Background(),
		"b1",
		"owner-1",
		"Новое имя",
		[]domain.Section{
			{ID: "s1", Title: "Плюсы +", Color: "blue"},
			{Title: "Итоги", Color: "#fff"},
		},
	)

	require.NoError(t, err)
	require.Equal(t, 1, env.uow.calls)
	require.Equal(t, "Новое имя", board.Title)
	require.Len(t, sections, 2)
	require.Equal(t, "s1", sections[0].ID)
	require.Equal(t, "Плюсы +", sections[0].Title)
	require.Equal(t, "blue", sections[0].Color)
	require.Equal(t, "new-1", sections[1].ID)
	require.Equal(t, "Итоги", sections[1].Title)
	require.Equal(t, "b1", sections[1].BoardID)

	require.Equal(t, "Новое имя", env.boards.boards["b1"].Title)
	require.Contains(t, env.sections.sections, "s1")
	require.Contains(t, env.sections.sections, "new-1")
	require.NotContains(t, env.sections.sections, "s2")
	require.Equal(t, []string{"board.updated"}, env.broadcaster.events)
}

func TestBoardsService_EditBoard_DeleteAll(t *testing.T) {
	env := newEditBoardEnv(false)

	_, sections, err := env.service.EditBoard(context.Background(), "b1", "owner-1", "Новое имя", nil)

	require.NoError(t, err)
	require.Empty(t, sections)
	require.Equal(t, 0, env.sections.editCalls)
	require.Empty(t, env.sections.sections)
	require.Equal(t, []string{"board.updated"}, env.broadcaster.events)
}

func TestBoardsService_EditBoard_UnknownSectionId(t *testing.T) {
	env := newEditBoardEnv(false)

	_, _, err := env.service.EditBoard(
		context.Background(),
		"b1",
		"owner-1",
		"Новое имя",
		[]domain.Section{{ID: "foreign", Title: "Чужая", Color: "red"}},
	)

	require.ErrorIs(t, err, core_errors.ErrInvalidArgument)
	require.Equal(t, 0, env.sections.editCalls)
	require.Equal(t, 0, env.sections.deleteCalls)
	require.Empty(t, env.broadcaster.events)
	require.Equal(t, "Старое имя", env.boards.boards["b1"].Title)
}

func TestBoardsService_EditBoard_DuplicateSectionId(t *testing.T) {
	env := newEditBoardEnv(false)

	_, _, err := env.service.EditBoard(
		context.Background(),
		"b1",
		"owner-1",
		"Новое имя",
		[]domain.Section{
			{ID: "s1", Title: "Раз", Color: "red"},
			{ID: "s1", Title: "Два", Color: "blue"},
		},
	)

	require.ErrorIs(t, err, core_errors.ErrInvalidArgument)
	require.Equal(t, 0, env.sections.editCalls)
	require.Empty(t, env.broadcaster.events)
}

func TestBoardsService_EditBoard_NotOwner(t *testing.T) {
	env := newEditBoardEnv(false)

	_, _, err := env.service.EditBoard(context.Background(), "b1", "intruder", "Новое имя", nil)

	require.ErrorIs(t, err, core_errors.ErrForbidden)
	require.Equal(t, 0, env.sections.editCalls)
	require.Equal(t, 0, env.sections.deleteCalls)
	require.Equal(t, "Старое имя", env.boards.boards["b1"].Title)
	require.Empty(t, env.broadcaster.events)
}

func TestBoardsService_EditBoard_NotFound(t *testing.T) {
	env := newEditBoardEnv(false)

	_, _, err := env.service.EditBoard(context.Background(), "missing", "owner-1", "Новое имя", nil)

	require.ErrorIs(t, err, core_errors.ErrNotFound)
	require.Empty(t, env.broadcaster.events)
}

func TestBoardsService_EditBoard_Locked(t *testing.T) {
	env := newEditBoardEnv(true)

	_, _, err := env.service.EditBoard(context.Background(), "b1", "owner-1", "Новое имя", nil)

	require.ErrorIs(t, err, core_errors.ErrConflict)
	require.Equal(t, 0, env.sections.editCalls)
	require.Equal(t, 0, env.sections.deleteCalls)
	require.Equal(t, "Старое имя", env.boards.boards["b1"].Title)
	require.Empty(t, env.broadcaster.events)
}

func TestBoardsService_EditBoard_EmptyTitle(t *testing.T) {
	for _, title := range []string{"", "   "} {
		env := newEditBoardEnv(false)

		_, _, err := env.service.EditBoard(context.Background(), "b1", "owner-1", title, nil)

		require.ErrorIs(t, err, core_errors.ErrInvalidArgument)
		require.Equal(t, 0, env.sections.editCalls)
		require.Equal(t, "Старое имя", env.boards.boards["b1"].Title)
		require.Empty(t, env.broadcaster.events)
	}
}

func TestBoardsService_EditBoard_ExistingSectionValidationError(t *testing.T) {
	env := newEditBoardEnv(false)

	_, _, err := env.service.EditBoard(
		context.Background(),
		"b1",
		"owner-1",
		"Новое имя",
		[]domain.Section{{ID: "s1", Title: "   ", Color: "red"}},
	)

	require.ErrorIs(t, err, core_errors.ErrInvalidArgument)
	require.Equal(t, 0, env.sections.editCalls)
	require.Empty(t, env.broadcaster.events)
}

func TestBoardsService_EditBoard_SaveErrorDoesNotPublish(t *testing.T) {
	env := newEditBoardEnv(false)
	env.sections.errOnEdit = errors.New("boom")

	_, _, err := env.service.EditBoard(
		context.Background(),
		"b1",
		"owner-1",
		"Новое имя",
		[]domain.Section{{ID: "s1", Title: "Плюсы", Color: "green"}},
	)

	require.Error(t, err)
	require.Empty(t, env.broadcaster.events)
	require.Equal(t, "Старое имя", env.boards.boards["b1"].Title)
}
