package templates_service

import (
	"context"
	"golang-clean-server/internal/core/domain"
)

type TemplatesService struct {
	templatesRepository TemplatesRepository
}

type TemplatesRepository interface {
	CreateTemplate(ctx context.Context, template domain.Template) (domain.Template, error)
	GetTemplates(ctx context.Context, ownerId string) ([]domain.Template, error)
	DeleteTemplate(ctx context.Context, templateId string, authorId string) error
}

func NewTemplatesService(templatesRepository TemplatesRepository) *TemplatesService {
	return &TemplatesService{templatesRepository: templatesRepository}
}
