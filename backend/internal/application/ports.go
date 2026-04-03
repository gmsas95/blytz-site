package application

import (
	"context"

	"github.com/blytz-site/control-plane/internal/domain"
)

type TemplateRepository interface {
	ListActive(ctx context.Context) ([]domain.SiteTemplate, error)
	GetByCode(ctx context.Context, code string) (domain.SiteTemplate, bool, error)
}

type SiteRepository interface {
	CreateSite(ctx context.Context, site domain.Site) (domain.Site, error)
	ListSites(ctx context.Context) ([]domain.Site, error)
	UpdateSiteProvisioningResources(ctx context.Context, update domain.SiteProvisionUpdate) error
}

type SubscriptionRepository interface {
	GetSubscriptionByID(ctx context.Context, id string) (domain.Subscription, bool, error)
	UpsertSubscription(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
}

type ProvisionJobRepository interface {
	CreateProvisionJob(ctx context.Context, job domain.ProvisionJob) (domain.ProvisionJob, error)
	ListProvisionJobs(ctx context.Context) ([]domain.ProvisionJob, error)
	UpdateProvisionJobStatus(ctx context.Context, id string, status string, lastError string) error
	CreateProvisionJobStep(ctx context.Context, step domain.ProvisionJobStep) (domain.ProvisionJobStep, error)
	ListProvisionJobSteps(ctx context.Context, jobID string) ([]domain.ProvisionJobStep, error)
}

type AuditEventRepository interface {
	CreateAuditEvent(ctx context.Context, event domain.AuditEvent) (domain.AuditEvent, error)
	ListAuditEvents(ctx context.Context) ([]domain.AuditEvent, error)
}
