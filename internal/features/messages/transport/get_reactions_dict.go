package messages_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
)

type ReactionDictResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Char string `json:"char"`
}

type GetReactionsDictResponse struct {
	Reactions []ReactionDictResponse `json:"reactions"`
}

func (h *MessagesHandler) GetReactionsDict(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	reactionDomains, err := h.messagesService.GetReactionsDict(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get reactions")
		return
	}

	reactionsResponse := make([]ReactionDictResponse, 0, len(reactionDomains))

	for _, r := range reactionDomains {

		reactionsResponse = append(reactionsResponse, ReactionDictResponse{
			ID:   r.ID,
			Name: r.Name,
			Char: r.Char,
		})

	}

	response := GetReactionsDictResponse{
		Reactions: reactionsResponse,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
