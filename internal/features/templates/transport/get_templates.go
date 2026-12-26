package templates_transport

import (
	core_logger "golang-clean-server/internal/core/logger"
	core_service_tokens "golang-clean-server/internal/core/service/tokens"
	core_response "golang-clean-server/internal/core/transport/response"
	"net/http"
	"time"
)

type TemplateSectionResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"`
}

type TemplateItemResponse struct {
	ID        string                    `json:"id"`
	Title     string                    `json:"title"`
	CreatedAt time.Time                 `json:"createdAt"`
	Sections  []TemplateSectionResponse `json:"sections"`
}

type GetTemplatesResponse struct {
	Templates []TemplateItemResponse `json:"templates"`
}

func (h *TemplatesHandler) GetTemplates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log := core_logger.FromContext(ctx)

	responseHandler := core_response.NewResponseHandler(log, w)

	claims := core_service_tokens.FromContext(ctx)

	templateDomains, err := h.templatesService.GetTemplates(ctx, claims.UserID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get templates")
		return
	}

	responseTemplates := make([]TemplateItemResponse, 0, len(templateDomains))

	for _, template := range templateDomains {

		sections := make([]TemplateSectionResponse, 0, len(template.Sections))
		for _, s := range template.Sections {
			sections = append(sections, TemplateSectionResponse{
				ID:    s.ID,
				Title: s.Title,
				Color: s.Color,
			})
		}

		responseTemplates = append(responseTemplates, TemplateItemResponse{
			ID:        template.ID,
			Title:     template.Title,
			CreatedAt: template.CreatedAt,
			Sections:  sections,
		})
	}

	response := GetTemplatesResponse{
		Templates: responseTemplates,
	}

	responseHandler.JsonResponse(response, http.StatusOK)
}
