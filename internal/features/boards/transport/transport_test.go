package boards_transport

import (
	"bytes"
	"context"
	"encoding/json"
	"golang-clean-server/internal/core/domain"
	core_errors "golang-clean-server/internal/core/errors"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type mockBoardsService struct {
	mock.Mock
}

func newMockBoardsService() *mockBoardsService {
	return &mockBoardsService{}
}

func (s *mockBoardsService) CreateBoard(ctx context.Context, board domain.Board) (domain.Board, error) {

	args := s.Called(ctx, board)

	var res domain.Board

	if args.Get(0) != nil {
		res = args.Get(0).(domain.Board)
	}

	err := args.Error(1)

	return res, err
}

func (s *mockBoardsService) DeleteBoard(ctx context.Context, boardId string, userId string) error {

	args := s.Called(ctx, boardId, userId)

	err := args.Error(0)

	return err
}

func (s *mockBoardsService) GetBoardsByOwnerId(ctx context.Context, ownerId string) ([]domain.Board, error) {

	args := s.Called(ctx, ownerId)

	var res []domain.Board

	if args.Get(0) != nil {
		res = args.Get(0).([]domain.Board)
	}

	err := args.Error(1)

	return res, err
}

func (s *mockBoardsService) GetBoard(ctx context.Context, boardId string) (domain.Board, error) {

	args := s.Called(ctx, boardId)

	var res domain.Board

	if args.Get(0) != nil {
		res = args.Get(0).(domain.Board)
	}

	return res, args.Error(1)
}

func (s *mockBoardsService) GetSections(ctx context.Context, boardId string) ([]domain.Section, error) {

	args := s.Called(ctx, boardId)

	var res []domain.Section

	if args.Get(0) != nil {
		res = args.Get(0).([]domain.Section)
	}

	return res, args.Error(1)
}

func (s *mockBoardsService) LockBoard(ctx context.Context, boardId string, userId string) error {

	args := s.Called(ctx, boardId, userId)

	return args.Error(0)
}

func (s *mockBoardsService) UnlockBoard(ctx context.Context, boardId string, userId string) error {

	args := s.Called(ctx, boardId, userId)

	return args.Error(0)
}

func (s *mockBoardsService) EditBoard(ctx context.Context, boardId string, userId string, title string, sections []domain.Section) (domain.Board, []domain.Section, error) {

	args := s.Called(ctx, boardId, userId, title, sections)

	var board domain.Board
	if args.Get(0) != nil {
		board = args.Get(0).(domain.Board)
	}

	var resSections []domain.Section
	if args.Get(1) != nil {
		resSections = args.Get(1).([]domain.Section)
	}

	return board, resSections, args.Error(2)
}

type mockTokenManager struct {
	mock.Mock
}

func newMockTokenManager() *mockTokenManager {
	return &mockTokenManager{}
}

func (m *mockTokenManager) Generate(claims core_service_tokens.TokenClaims, tokenType core_service_tokens.TokenType, ttl time.Duration) (string, error) {

	args := m.Called(claims, tokenType, ttl)

	var res string

	if args.Get(0) != nil {
		res = args.Get(0).(string)
	}

	err := args.Error(1)

	return res, err
}

func (m *mockTokenManager) Parse(token string, tokenType core_service_tokens.TokenType) (*core_service_tokens.TokenClaims, error) {

	args := m.Called(token, tokenType)

	var res *core_service_tokens.TokenClaims

	if args.Get(0) != nil {
		res = args.Get(0).(*core_service_tokens.TokenClaims)
	}

	err := args.Error(1)

	return res, err
}

func TestBoardsHandler_CreateBoard(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()

	expectedBoard := domain.Board{ID: "123", Title: "Тестовая доска"}

	handler := NewBoardsHandler(mockService, mockTokenManager)

	mockService.On("CreateBoard", mock.Anything, mock.MatchedBy(func(b domain.Board) bool {
		return b.Title == "Тестовая доска"
	})).Return(expectedBoard, nil)

	requestBody, err := json.Marshal(map[string]string{"title": "Тестовая доска"})

	require.NoError(t, err)

	req, err := http.NewRequest("POST", "/boards", bytes.NewBuffer(requestBody))

	testLogger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	testClaims := &core_service_tokens.TokenClaims{
		UserID: "owner-1",
	}

	ctx := req.Context()
	ctx = core_logger.ToContext(ctx, testLogger)
	ctx = core_service_tokens.WithClaims(ctx, testClaims)
	req = req.WithContext(ctx)

	require.NoError(t, err)

	rr := httptest.NewRecorder()

	handler.CreateBoard(rr, req)

	require.Equal(t, http.StatusCreated, rr.Code)

	var actualBoard domain.Board

	err = json.Unmarshal(rr.Body.Bytes(), &actualBoard)

	require.NoError(t, err)

	require.Equal(t, expectedBoard.ID, actualBoard.ID)
	require.Equal(t, expectedBoard.Title, actualBoard.Title)

	mockService.AssertExpectations(t)
	mockTokenManager.AssertExpectations(t)
}

func TestBoardsHandler_GetBoard(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()

	boardID := "11111111-1111-1111-1111-111111111111"
	expectedSections := []domain.Section{
		{ID: "sec-1", Title: "Секция 1", Color: "red", BoardID: boardID},
	}
	expectedBoard := domain.Board{ID: boardID, Title: "board-title", OwnerID: "owner-1", IsLocked: true}

	handler := NewBoardsHandler(mockService, mockTokenManager)

	mockService.On("GetBoard", mock.Anything, boardID).Return(expectedBoard, nil)
	mockService.On("GetSections", mock.Anything, boardID).Return(expectedSections, nil)

	req, err := http.NewRequest(http.MethodGet, "/boards/"+boardID, nil)
	require.NoError(t, err)
	req.SetPathValue("id", boardID)

	testLogger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}
	req = req.WithContext(core_logger.ToContext(req.Context(), testLogger))

	rr := httptest.NewRecorder()

	handler.GetBoard(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var actual GetBoardResponse
	err = json.Unmarshal(rr.Body.Bytes(), &actual)
	require.NoError(t, err)
	require.Equal(t, boardID, actual.ID)
	require.Equal(t, "board-title", actual.Title)
	require.Equal(t, "owner-1", actual.OwnerID)
	require.True(t, actual.IsLocked)
	require.Len(t, actual.Sections, 1)
	require.Equal(t, "sec-1", actual.Sections[0].ID)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_LockBoard(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()

	boardID := "11111111-1111-1111-1111-111111111111"

	handler := NewBoardsHandler(mockService, mockTokenManager)

	mockService.On("LockBoard", mock.Anything, boardID, "owner-1").Return(nil)

	req, err := http.NewRequest(http.MethodPost, "/boards/"+boardID+"/lock", nil)
	require.NoError(t, err)
	req.SetPathValue("id", boardID)

	testLogger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := core_logger.ToContext(req.Context(), testLogger)
	ctx = core_service_tokens.WithClaims(ctx, &core_service_tokens.TokenClaims{UserID: "owner-1"})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()

	handler.LockBoard(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_LockBoard_Forbidden(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()

	boardID := "11111111-1111-1111-1111-111111111111"

	handler := NewBoardsHandler(mockService, mockTokenManager)

	mockService.On("LockBoard", mock.Anything, boardID, "intruder").Return(core_errors.ErrForbidden)

	req, err := http.NewRequest(http.MethodPost, "/boards/"+boardID+"/lock", nil)
	require.NoError(t, err)
	req.SetPathValue("id", boardID)

	testLogger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := core_logger.ToContext(req.Context(), testLogger)
	ctx = core_service_tokens.WithClaims(ctx, &core_service_tokens.TokenClaims{UserID: "intruder"})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()

	handler.LockBoard(rr, req)

	require.Equal(t, http.StatusForbidden, rr.Code)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_GetBoardsByOwnerId_Error(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()

	handler := NewBoardsHandler(mockService, mockTokenManager)

	mockService.On("GetBoardsByOwnerId", mock.Anything, "owner-1").Return(nil, core_errors.ErrInternal)

	req, err := http.NewRequest(http.MethodGet, "/boards", nil)
	require.NoError(t, err)

	testLogger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := core_logger.ToContext(req.Context(), testLogger)
	ctx = core_service_tokens.WithClaims(ctx, &core_service_tokens.TokenClaims{UserID: "owner-1"})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()

	handler.GetBoardsByOwnerId(rr, req)

	require.Equal(t, http.StatusInternalServerError, rr.Code)

	var body map[string]string
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body), "ответ должен содержать ровно одно JSON-тело")

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_UnlockBoard(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()

	boardID := "11111111-1111-1111-1111-111111111111"

	handler := NewBoardsHandler(mockService, mockTokenManager)

	mockService.On("UnlockBoard", mock.Anything, boardID, "owner-1").Return(nil)

	req, err := http.NewRequest(http.MethodPost, "/boards/"+boardID+"/unlock", nil)
	require.NoError(t, err)
	req.SetPathValue("id", boardID)

	testLogger := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := core_logger.ToContext(req.Context(), testLogger)
	ctx = core_service_tokens.WithClaims(ctx, &core_service_tokens.TokenClaims{UserID: "owner-1"})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()

	handler.UnlockBoard(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	mockService.AssertExpectations(t)
}

func newEditBoardRequest(t *testing.T, body string, boardID string, userID string) *http.Request {
	req, err := http.NewRequest(http.MethodPut, "/boards/"+boardID+"/structure", bytes.NewBufferString(body))
	require.NoError(t, err)
	req.SetPathValue("id", boardID)

	testLogger := &core_logger.Logger{Logger: zap.NewNop()}
	ctx := core_logger.ToContext(req.Context(), testLogger)
	ctx = core_service_tokens.WithClaims(ctx, &core_service_tokens.TokenClaims{UserID: userID})

	return req.WithContext(ctx)
}

func TestBoardsHandler_EditBoard(t *testing.T) {
	mockService := newMockBoardsService()
	mockTokenManager := newMockTokenManager()
	handler := NewBoardsHandler(mockService, mockTokenManager)

	boardID := "11111111-1111-1111-1111-111111111111"
	sectionID := "22222222-2222-2222-2222-222222222222"

	expectedBoard := domain.Board{ID: boardID, Title: "Новое имя", OwnerID: "owner-1"}
	expectedSections := []domain.Section{
		{ID: sectionID, Title: "Плюсы", Color: "#52b788", BoardID: boardID},
		{ID: "new-1", Title: "Новая", Color: "#888888", BoardID: boardID},
	}

	mockService.On("EditBoard", mock.Anything, boardID, "owner-1", "Новое имя", mock.MatchedBy(func(sections []domain.Section) bool {
		return len(sections) == 2 &&
			sections[0].ID == sectionID &&
			sections[0].Title == "Плюсы" &&
			sections[1].ID == "" &&
			sections[1].Title == "Новая" &&
			sections[1].Color == "#888888"
	})).Return(expectedBoard, expectedSections, nil)

	body := `{"title":"Новое имя","sections":[{"id":"` + sectionID + `","title":"Плюсы","color":"#52b788"},{"title":"Новая","color":"#888888"}]}`
	req := newEditBoardRequest(t, body, boardID, "owner-1")

	rr := httptest.NewRecorder()
	handler.EditBoard(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var actual GetBoardResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &actual))
	require.Equal(t, boardID, actual.ID)
	require.Equal(t, "Новое имя", actual.Title)
	require.Equal(t, "owner-1", actual.OwnerID)
	require.Len(t, actual.Sections, 2)
	require.Equal(t, "new-1", actual.Sections[1].ID)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_EditBoard_InvalidBody(t *testing.T) {
	boardID := "11111111-1111-1111-1111-111111111111"
	sectionID := "22222222-2222-2222-2222-222222222222"

	cases := []struct {
		name string
		body string
	}{
		{name: "нет title доски", body: `{"sections":[]}`},
		{name: "пустой title секции", body: `{"title":"доска","sections":[{"title":"","color":"#fff"}]}`},
		{name: "нет color секции", body: `{"title":"доска","sections":[{"title":"секция"}]}`},
		{name: "пустой title доски", body: `{"title":"","sections":[{"id":"` + sectionID + `","title":"секция","color":"#fff"}]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockService := newMockBoardsService()
			handler := NewBoardsHandler(mockService, newMockTokenManager())

			req := newEditBoardRequest(t, tc.body, boardID, "owner-1")

			rr := httptest.NewRecorder()
			handler.EditBoard(rr, req)

			require.Equal(t, http.StatusBadRequest, rr.Code)
			mockService.AssertNotCalled(t, "EditBoard")
		})
	}
}

func TestBoardsHandler_EditBoard_EmptySections(t *testing.T) {
	mockService := newMockBoardsService()
	handler := NewBoardsHandler(mockService, newMockTokenManager())

	boardID := "11111111-1111-1111-1111-111111111111"
	expectedBoard := domain.Board{ID: boardID, Title: "Новое имя", OwnerID: "owner-1"}

	mockService.On("EditBoard", mock.Anything, boardID, "owner-1", "Новое имя", mock.MatchedBy(func(sections []domain.Section) bool {
		return len(sections) == 0
	})).Return(expectedBoard, []domain.Section{}, nil)

	req := newEditBoardRequest(t, `{"title":"Новое имя","sections":[]}`, boardID, "owner-1")

	rr := httptest.NewRecorder()
	handler.EditBoard(rr, req)

	require.Equal(t, http.StatusOK, rr.Code)

	var actual GetBoardResponse
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &actual))
	require.Len(t, actual.Sections, 0)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_EditBoard_Forbidden(t *testing.T) {
	mockService := newMockBoardsService()
	handler := NewBoardsHandler(mockService, newMockTokenManager())

	boardID := "11111111-1111-1111-1111-111111111111"

	mockService.On("EditBoard", mock.Anything, boardID, "intruder", "Новое имя", mock.MatchedBy(func(sections []domain.Section) bool {
		return len(sections) == 0
	})).Return(domain.Board{}, nil, core_errors.ErrForbidden)

	req := newEditBoardRequest(t, `{"title":"Новое имя","sections":[]}`, boardID, "intruder")

	rr := httptest.NewRecorder()
	handler.EditBoard(rr, req)

	require.Equal(t, http.StatusForbidden, rr.Code)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_EditBoard_NotFound(t *testing.T) {
	mockService := newMockBoardsService()
	handler := NewBoardsHandler(mockService, newMockTokenManager())

	boardID := "11111111-1111-1111-1111-111111111111"

	mockService.On("EditBoard", mock.Anything, boardID, "owner-1", "Новое имя", mock.MatchedBy(func(sections []domain.Section) bool {
		return len(sections) == 0
	})).Return(domain.Board{}, nil, core_errors.ErrNotFound)

	req := newEditBoardRequest(t, `{"title":"Новое имя","sections":[]}`, boardID, "owner-1")

	rr := httptest.NewRecorder()
	handler.EditBoard(rr, req)

	require.Equal(t, http.StatusNotFound, rr.Code)

	mockService.AssertExpectations(t)
}

func TestBoardsHandler_EditBoard_Conflict(t *testing.T) {
	mockService := newMockBoardsService()
	handler := NewBoardsHandler(mockService, newMockTokenManager())

	boardID := "11111111-1111-1111-1111-111111111111"

	mockService.On("EditBoard", mock.Anything, boardID, "owner-1", "Новое имя", mock.MatchedBy(func(sections []domain.Section) bool {
		return len(sections) == 0
	})).Return(domain.Board{}, nil, core_errors.ErrConflict)

	req := newEditBoardRequest(t, `{"title":"Новое имя","sections":[]}`, boardID, "owner-1")

	rr := httptest.NewRecorder()
	handler.EditBoard(rr, req)

	require.Equal(t, http.StatusConflict, rr.Code)

	mockService.AssertExpectations(t)
}
