package application

import (
	"context"
	"errors"
	"testing"

	"github.com/blytz-site/control-plane/internal/domain"
	"github.com/blytz-site/control-plane/internal/infrastructure/persistence/memory"
)

func TestListPendingJobs(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_2", SiteID: "site_2", Status: "running"})

	service := NewProvisioningService(store)
	items, err := service.ListPendingJobs(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 pending job, got %d", len(items))
	}

	if items[0].ID != "job_1" {
		t.Fatalf("unexpected job id: %q", items[0].ID)
	}
}

type testProvisionExecutor struct {
	err error
}

func (e testProvisionExecutor) Execute(_ context.Context, _ domain.ProvisionJob) error {
	return e.err
}

func TestProcessPendingJobsTransitionsToSucceeded(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})

	service := NewProvisioningService(store)
	processed, err := service.ProcessPendingJobs(context.Background(), testProvisionExecutor{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(processed) != 1 || processed[0].Status != "succeeded" {
		t.Fatalf("unexpected processed jobs: %+v", processed)
	}
}

func TestProcessPendingJobsTransitionsToFailed(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})

	service := NewProvisioningService(store)
	processed, err := service.ProcessPendingJobs(context.Background(), testProvisionExecutor{err: errors.New("cloudflare unavailable")})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(processed) != 1 || processed[0].Status != "failed" {
		t.Fatalf("unexpected processed jobs: %+v", processed)
	}
}
