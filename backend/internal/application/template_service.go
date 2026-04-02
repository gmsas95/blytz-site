package application

import (
	"context"

	"github.com/blytz-site/control-plane/internal/domain"
)

type TemplateService struct {
	repo TemplateRepository
}

func NewTemplateService(repo TemplateRepository) TemplateService {
	return TemplateService{repo: repo}
}

func (s TemplateService) ListTemplates(ctx context.Context) ([]domain.SiteTemplate, error) {
	return s.repo.ListActive(ctx)
}
