package templates_service

import (
	"context"
	"fmt"
)

func (s *TemplatesService) DeleteTemplate(ctx context.Context, templateId string, userId string) error {

	if err := s.templatesRepository.DeleteTemplate(ctx, templateId, userId); err != nil {
		return fmt.Errorf("delete template: %w", err)
	}

	return nil
}
