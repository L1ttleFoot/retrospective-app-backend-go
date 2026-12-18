package boards_transport

import (
	"golang-clean-server/internal/core/domain"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
	"time"
)

type SectionItemRequest struct {
	ID    string `json:"id"`
	Title string `json:"title" validate:"required"`
	Color string `json:"color" validate:"required"`
}

type EditBoardRequest struct {
	Title    string               `json:"title" validate:"required"`
	Sections []SectionItemRequest `json:"sections" validate:"dive"`
}

type SectionItemResponse struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Color   string `json:"color"`
	BoardId string `json:"boardId"`
}

type EditBoardResponse struct {
	ID        string                `json:"id"`
	Title     string                `json:"title"`
	OwnerID   string                `json:"ownerId"`
	CreatedAt time.Time             `json:"createdAt"`
	IsLocked  bool                  `json:"isLocked"`
	Sections  []SectionItemResponse `json:"sections"`
}

func (h *BoardsHandler) EditBoard(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	claims := core_service_tokens.FromContext(ctx)

	boardId, err := core_request.GetPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	var request EditBoardRequest

	if err := core_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	domainSections := make([]domain.Section, 0, len(request.Sections))
	for _, s := range request.Sections {
		domainSections = append(domainSections, domain.Section{ID: s.ID, Title: s.Title, Color: s.Color})
	}

	board, sections, err := h.boardsService.EditBoard(ctx, boardId, claims.UserID, request.Title, domainSections)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to edit board")
		return
	}

	responseSections := make([]SectionItemResponse, 0, len(sections))
	for _, s := range sections {
		responseSections = append(responseSections, SectionItemResponse{
			ID:      s.ID,
			Title:   s.Title,
			Color:   s.Color,
			BoardId: s.BoardID,
		})
	}

	response := EditBoardResponse{
		ID:        board.ID,
		Title:     board.Title,
		OwnerID:   board.OwnerID,
		CreatedAt: board.CreatedAt,
		IsLocked:  board.IsLocked,
		Sections:  responseSections,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
