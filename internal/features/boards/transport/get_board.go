package boards_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
	"time"
)

type BoardSectionResponse struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Color   string `json:"color"`
	BoardID string `json:"boardId"`
}

type GetBoardResponse struct {
	ID        string                 `json:"id"`
	Title     string                 `json:"title"`
	OwnerID   string                 `json:"ownerId"`
	CreatedAt time.Time              `json:"createdAt"`
	IsLocked  bool                   `json:"isLocked"`
	Sections  []BoardSectionResponse `json:"sections"`
}

func (h *BoardsHandler) GetBoard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	boardId, err := core_request.GetPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	boardDomain, err := h.boardsService.GetBoard(ctx, boardId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get board")
		return
	}

	sectionDomains, err := h.boardsService.GetSections(ctx, boardId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get board")
		return
	}

	responseSections := make([]BoardSectionResponse, len(sectionDomains))

	for i, s := range sectionDomains {
		responseSections[i] = BoardSectionResponse{
			ID:      s.ID,
			Title:   s.Title,
			Color:   s.Color,
			BoardID: s.BoardID,
		}
	}

	response := GetBoardResponse{
		ID:        boardDomain.ID,
		Title:     boardDomain.Title,
		OwnerID:   boardDomain.OwnerID,
		CreatedAt: boardDomain.CreatedAt,
		IsLocked:  boardDomain.IsLocked,
		Sections:  responseSections,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
