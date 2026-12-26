package admin_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type ReactionResponse struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Char       string `json:"char"`
	UsageCount int    `json:"usageCount"`
}

type GetReactionsResponse struct {
	Reactions []ReactionResponse `json:"reactions"`
}

func (h *AdminHandler) GetReactions(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	claims := core_service_tokens.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	reactionDomains, err := h.adminService.GetReactions(ctx, claims.UserID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get reactions")
		return
	}

	reactionsResponse := make([]ReactionResponse, 0, len(reactionDomains))

	for _, r := range reactionDomains {

		reactionsResponse = append(reactionsResponse, ReactionResponse{
			ID:         r.ID,
			Name:       r.Name,
			Char:       r.Char,
			UsageCount: r.UsageCount,
		})

	}

	response := GetReactionsResponse{
		Reactions: reactionsResponse,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
