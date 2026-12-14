package templates_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

func (h *TemplatesHandler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	templateId, err := core_request.GetPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	claims := core_service_tokens.FromContext(ctx)

	if err := h.templatesService.DeleteTemplate(ctx, templateId, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete template")
		return
	}

	responseHandler.EmptyResponse(http.StatusOK)
}
