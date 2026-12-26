package admin_transport

import (
	"golang-clean-server/internal/core/domain"
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type CreateRoleRequest struct {
	Value string `json:"value" validate:"required"`
}

func (h *AdminHandler) CreateRole(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	var request CreateRoleRequest

	if err := core_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	if err := h.adminService.CreateRole(ctx, domain.Role{Role: request.Value}, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to create role")
		return
	}

	responseHandler.EmptyResponse(http.StatusOK)
}
