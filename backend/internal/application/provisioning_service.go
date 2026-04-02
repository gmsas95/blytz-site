package application

import (
	"context"
	"errors"

	"github.com/blytz-site/control-plane/internal/domain"
)

var ErrNilProvisionExecutor = errors.New("nil provision executor")

type ProvisionExecutor interface {
	Execute(ctx context.Context, job domain.ProvisionJob) error
}

type ProvisioningService struct {
	jobs ProvisionJobRepository
}

func NewProvisioningService(jobs ProvisionJobRepository) ProvisioningService {
	return ProvisioningService{jobs: jobs}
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

		err := executor.Execute(ctx, job)
		if err != nil {
			if updateErr := s.jobs.UpdateProvisionJobStatus(ctx, job.ID, "failed", err.Error()); updateErr != nil {
				return processed, updateErr
			}
			job.Status = "failed"
			processed = append(processed, job)
			continue
		}

		if err := s.jobs.UpdateProvisionJobStatus(ctx, job.ID, "succeeded", ""); err != nil {
			return processed, err
		}
		job.Status = "succeeded"
		processed = append(processed, job)
	}

	return processed, nil
}
