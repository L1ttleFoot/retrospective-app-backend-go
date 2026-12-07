package templates_repository

import (
	"context"
	"fmt"
	"golang-clean-server/internal/core/domain"
	"time"
)

func (r *TemplatesRepository) GetTemplates(ctx context.Context, ownerId string) ([]domain.Template, error) {

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := r.q.GetTemplates(ctx, ownerId)
	if err != nil {
		return nil, fmt.Errorf("get templates by author id: %w", err)
	}

	if len(rows) == 0 {
		return []domain.Template{}, nil
	}

	templateIDs := make([]string, 0, len(rows))

	for _, t := range rows {
		templateIDs = append(templateIDs, t.ID)
	}

	secRows, err := r.q.GetSectionsByTemplateId(ctx, templateIDs)
	if err != nil {
		return nil, fmt.Errorf("get sections_templates by author id: %w", err)
	}

	sectionsByTemplate := make(map[string][]domain.TemplateSection, len(rows))
	for _, s := range secRows {
		sectionsByTemplate[s.TemplateID] = append(sectionsByTemplate[s.TemplateID], domain.TemplateSection{
			ID:    s.ID,
			Title: s.Title,
			Color: s.Color,
		})
	}

	templateDomains := make([]domain.Template, 0, len(rows))
	for _, t := range rows {
		sections := sectionsByTemplate[t.ID]
		if sections == nil {
			sections = make([]domain.TemplateSection, 0)
		}
		templateDomains = append(templateDomains, domain.Template{
			ID:        t.ID,
			Title:     t.Title,
			CreatedAt: t.CreatedAt,
			Sections:  sections,
		})
	}

	return templateDomains, nil
}
