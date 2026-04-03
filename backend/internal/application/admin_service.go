package application

import (
	"context"

	"github.com/blytz-site/control-plane/internal/domain"
)

type AdminService struct {
	jobs  ProvisionJobRepository
	audit AuditEventRepository
}

func NewAdminService(jobs ProvisionJobRepository, audit AuditEventRepository) AdminService {
	return AdminService{jobs: jobs, audit: audit}
}

func (s AdminService) ListJobs(ctx context.Context) ([]domain.ProvisionJob, error) {
	return s.jobs.ListProvisionJobs(ctx)
}

func (s AdminService) ListAuditEvents(ctx context.Context) ([]domain.AuditEvent, error) {
	return s.audit.ListAuditEvents(ctx)
}
