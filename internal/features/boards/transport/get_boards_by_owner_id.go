package boards_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type BoardResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	OwnerID   string    `json:"ownerId"`
	CreatedAt time.Time `json:"createdAt"`
	IsLocked  bool      `json:"isLocked"`
}

type GetBoardsByOwnerIdResponse struct {
	Boards []BoardResponse `json:"boards"`
}

func (h *BoardsHandler) GetBoardsByOwnerId(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	log.Debug("claims from context", zap.String("UserID", claims.UserID))

	responseHandler := core_response.NewResponseHandler(log, w)

	boardDomains, err := h.boardsService.GetBoardsByOwnerId(ctx, claims.UserID)
	if err != nil {
		responseHandler.ErrorResponse(err, " failed to get boards list")
		return
	}

	boardsResponse := make([]BoardResponse, len(boardDomains))

	for i, v := range boardDomains {
		boardsResponse[i] = BoardResponse{
			ID:        v.ID,
			Title:     v.Title,
			OwnerID:   v.OwnerID,
			CreatedAt: v.CreatedAt,
			IsLocked:  v.IsLocked,
		}
	}

	response := GetBoardsByOwnerIdResponse{Boards: boardsResponse}

	responseHandler.JsonResponse(response, http.StatusOK)
}
