package messages_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

func (h *MessagesHandler) DeleteMessage(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	messageId, err := core_request.GetPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	if err := h.messagesService.DeleteMessage(ctx, messageId, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete message")
		return
	}

	responseHandler.EmptyResponse(http.StatusNoContent)
}
