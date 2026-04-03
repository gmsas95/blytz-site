package application

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/blytz-site/control-plane/internal/domain"
)

var ErrNilProvisionExecutor = errors.New("nil provision executor")

type ProvisionExecutionResult struct {
	Steps      []domain.ProvisionJobStep
	SiteUpdate domain.SiteProvisionUpdate
}

type ProvisionExecutor interface {
	Execute(ctx context.Context, job domain.ProvisionJob) (ProvisionExecutionResult, error)
}

type ProvisioningService struct {
	sites SiteRepository
	jobs  ProvisionJobRepository
	audit AuditEventRepository
}

func NewProvisioningService(sites SiteRepository, jobs ProvisionJobRepository, audit AuditEventRepository) ProvisioningService {
	return ProvisioningService{sites: sites, jobs: jobs, audit: audit}
}

func (s ProvisioningService) ListPendingJobs(ctx context.Context) ([]domain.ProvisionJob, error) {
	items, err := s.jobs.ListProvisionJobs(ctx)
	if err != nil {
		return nil, err
	}

	pending := make([]domain.ProvisionJob, 0, len(items))
	for _, item := range items {
		if item.Status == domain.ProvisionJobStatusPending {
			pending = append(pending, item)
		}
	}

	return pending, nil
}

func (s ProvisioningService) ProcessPendingJobs(ctx context.Context, executor ProvisionExecutor) ([]domain.ProvisionJob, error) {
	if executor == nil {
		return nil, ErrNilProvisionExecutor
	}

	pending, err := s.ListPendingJobs(ctx)
	if err != nil {
		return nil, err
	}

	processed := make([]domain.ProvisionJob, 0, len(pending))
	for _, job := range pending {
		if err := s.jobs.UpdateProvisionJobStatus(ctx, job.ID, "running", ""); err != nil {
			return processed, err
		}
		_ = s.writeAudit(ctx, job, domain.AuditActionProvisionJobStarted, domain.AuditOutcomeSuccess, "provisioning job started", map[string]string{})

		result, execErr := executor.Execute(ctx, job)
		if err := s.recordSteps(ctx, result.Steps); err != nil {
			return processed, err
		}
		if result.SiteUpdate.SiteID != "" {
			if err := s.sites.UpdateSiteProvisioningResources(ctx, result.SiteUpdate); err != nil {
				return processed, err
			}
		}

		if execErr != nil {
			if updateErr := s.jobs.UpdateProvisionJobStatus(ctx, job.ID, "failed", execErr.Error()); updateErr != nil {
				return processed, updateErr
			}
			_ = s.writeAudit(ctx, job, domain.AuditActionProvisionJobFailed, domain.AuditOutcomeFailure, "provisioning job failed", map[string]string{"last_error": execErr.Error()})
			job.Status = "failed"
			processed = append(processed, job)
			continue
		}

		if err := s.jobs.UpdateProvisionJobStatus(ctx, job.ID, "succeeded", ""); err != nil {
			return processed, err
		}
		_ = s.writeAudit(ctx, job, domain.AuditActionProvisionJobDone, domain.AuditOutcomeSuccess, "provisioning job succeeded", map[string]string{})
		job.Status = "succeeded"
		processed = append(processed, job)
	}

	return processed, nil
}

func (s ProvisioningService) recordSteps(ctx context.Context, steps []domain.ProvisionJobStep) error {
	for _, step := range steps {
		if _, err := s.jobs.CreateProvisionJobStep(ctx, step); err != nil {
			return err
		}
	}
	return nil
}

func (s ProvisioningService) writeAudit(ctx context.Context, job domain.ProvisionJob, action string, outcome string, summary string, metadata map[string]string) error {
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = s.audit.CreateAuditEvent(ctx, domain.AuditEvent{
		ID:           generateID(),
		ActorType:    domain.AuditActorTypeSystem,
		EntityType:   domain.AuditEntityTypeProvisionJob,
		EntityID:     job.ID,
		Action:       action,
		Outcome:      outcome,
		Summary:      summary,
		MetadataJSON: string(metadataJSON),
	})
	return err
}
