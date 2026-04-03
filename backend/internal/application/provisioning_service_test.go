package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/blytz-site/control-plane/internal/domain"
	"github.com/blytz-site/control-plane/internal/infrastructure/persistence/memory"
)

func TestListPendingJobs(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_2", SiteID: "site_2", Status: "running"})

	service := NewProvisioningService(store, store, store)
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
	err    error
	steps  []domain.ProvisionJobStep
	update domain.SiteProvisionUpdate
}

func (e testProvisionExecutor) Execute(_ context.Context, _ domain.ProvisionJob) (ProvisionExecutionResult, error) {
	return ProvisionExecutionResult{Steps: e.steps, SiteUpdate: e.update}, e.err
}

func TestProcessPendingJobsTransitionsToSucceeded(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateSite(context.Background(), domain.Site{ID: "site_1", Slug: "site-1", Name: "Site 1", TemplateCode: "marketing", TemplateVersion: "1.0.0", EmDashVersion: "0.1.x", Status: domain.SiteStatusRequested})
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})

	service := NewProvisioningService(store, store, store)
	processed, err := service.ProcessPendingJobs(context.Background(), testProvisionExecutor{steps: []domain.ProvisionJobStep{{ID: "step_1", JobID: "job_1", StepName: domain.ProvisionStepCreateWorker, Status: domain.ProvisionStepStatusSucceeded, MetadataJSON: `{"worker_name":"blytz-worker-site-1"}`}}, update: domain.SiteProvisionUpdate{SiteID: "site_1", WorkerName: "blytz-worker-site-1", D1DatabaseID: "d1_1", R2BucketName: "blytz-r2-site-1"}})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(processed) != 1 || processed[0].Status != "succeeded" {
		t.Fatalf("unexpected processed jobs: %+v", processed)
	}
	steps, err := store.ListProvisionJobSteps(context.Background(), "job_1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(steps) != 1 {
		t.Fatalf("expected 1 recorded step, got %d", len(steps))
	}
	sites, err := store.ListSites(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if sites[0].WorkerName != "blytz-worker-site-1" || sites[0].D1DatabaseID != "d1_1" || sites[0].R2BucketName != "blytz-r2-site-1" {
		t.Fatalf("unexpected site provisioning resources: %+v", sites[0])
	}
}

func TestProcessPendingJobsTransitionsToFailed(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateSite(context.Background(), domain.Site{ID: "site_1", Slug: "site-1", Name: "Site 1", TemplateCode: "marketing", TemplateVersion: "1.0.0", EmDashVersion: "0.1.x", Status: domain.SiteStatusRequested})
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})

	service := NewProvisioningService(store, store, store)
	processed, err := service.ProcessPendingJobs(context.Background(), testProvisionExecutor{steps: []domain.ProvisionJobStep{{ID: "step_1", JobID: "job_1", StepName: domain.ProvisionStepCreateWorker, Status: domain.ProvisionStepStatusFailed, MetadataJSON: `{"worker_name":"blytz-worker-site-1"}`, ErrorMessage: "cloudflare unavailable"}}, update: domain.SiteProvisionUpdate{SiteID: "site_1", WorkerName: "blytz-worker-site-1"}, err: errors.New("cloudflare unavailable")})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(processed) != 1 || processed[0].Status != "failed" {
		t.Fatalf("unexpected processed jobs: %+v", processed)
	}

	auditEvents, err := store.ListAuditEvents(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(auditEvents) != 2 {
		t.Fatalf("expected 2 audit events, got %d", len(auditEvents))
	}
	if auditEvents[0].Action != domain.AuditActionProvisionJobStarted {
		t.Fatalf("expected first audit action %q, got %q", domain.AuditActionProvisionJobStarted, auditEvents[0].Action)
	}
	if auditEvents[1].Action != domain.AuditActionProvisionJobFailed {
		t.Fatalf("unexpected audit events: %+v", auditEvents)
	}
	if !strings.Contains(auditEvents[1].MetadataJSON, "cloudflare unavailable") {
		t.Fatalf("expected failure metadata to mention executor error, got %q", auditEvents[1].MetadataJSON)
	}
}
