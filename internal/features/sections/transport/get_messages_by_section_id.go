package sections_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_request "golang-clean-server/internal/core/transport/request"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
	"time"
)

type MessageReactionResponse struct {
	Name       string `json:"name"`
	Char       string `json:"char"`
	Count      int    `json:"count"`
	IsSelected bool   `json:"isSelected"`
}

type MessageResponse struct {
	ID        string                    `json:"id"`
	Text      string                    `json:"text"`
	AuthorId  string                    `json:"authorId"`
	CreatedAt time.Time                 `json:"createdAt"`
	UpdatedAt time.Time                 `json:"updatedAt"`
	PinnedAt  *time.Time                `json:"pinnedAt"`
	SectionId string                    `json:"sectionId"`
	Reactions []MessageReactionResponse `json:"reactions"`
}

type GetMessagesBySectionIdResponse struct {
	Messages []MessageResponse `json:"messages" validate:"required"`
}

func (h *SectionsHandler) GetMessagesBySectionId(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	sectionId, err := core_request.GetPathValue(r, "sectionId")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id format")
		return
	}

	var userId *string
	if claims := core_service_tokens.FromContextOptional(ctx); claims != nil {
		userId = &claims.UserID
	}

	messageDomains, err := h.sectionsService.GetMessagesBySectionId(ctx, sectionId, userId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get messages list")
		return
	}

	messagesResponse := make([]MessageResponse, 0, len(messageDomains))

	for _, v := range messageDomains {

		reactionsResponse := make([]MessageReactionResponse, 0, len(v.Reactions))

		for _, r := range v.Reactions {
			reactionsResponse = append(reactionsResponse, MessageReactionResponse{
				Name:       r.Name,
				Char:       r.Char,
				Count:      r.Count,
				IsSelected: r.IsSelected,
			})
		}

		messagesResponse = append(messagesResponse, MessageResponse{
			ID:        v.ID,
			Text:      v.Text,
			AuthorId:  v.AuthorID,
			CreatedAt: v.CreatedAt,
			UpdatedAt: v.UpdatedAt,
			PinnedAt:  v.PinnedAt,
			SectionId: v.SectionID,
			Reactions: reactionsResponse,
		})
	}

	response := GetMessagesBySectionIdResponse{Messages: messagesResponse}

	responseHandler.JsonResponse(response, http.StatusOK)
}
