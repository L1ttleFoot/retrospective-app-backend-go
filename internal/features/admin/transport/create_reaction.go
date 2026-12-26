package admin_transport

import (
	"golang-clean-server/internal/core/domain"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type CreateReactionRequest struct {
	Name string `json:"name" validate:"required"`
	Char string `json:"char" validate:"required"`
}

func (h *AdminHandler) CreateReaction(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	var request CreateReactionRequest

	if err := core_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	if err := h.adminService.CreateReaction(ctx, domain.Reaction{Name: request.Name, Char: request.Char}, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to create reaction")
		return
	}

	responseHandler.EmptyResponse(http.StatusOK)
}
