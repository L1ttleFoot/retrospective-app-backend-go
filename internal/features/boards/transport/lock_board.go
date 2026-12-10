package boards_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

func (h *BoardsHandler) LockBoard(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	boardId, err := core_request.GetPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	claims := core_service_tokens.FromContext(ctx)

	if err := h.boardsService.LockBoard(ctx, boardId, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to lock board")
		return
	}

	responseHandler.EmptyResponse(http.StatusOK)
}

func (h *BoardsHandler) UnlockBoard(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	boardId, err := core_request.GetPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	claims := core_service_tokens.FromContext(ctx)

	if err := h.boardsService.UnlockBoard(ctx, boardId, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to unlock board")
		return
	}

	responseHandler.EmptyResponse(http.StatusOK)
}
