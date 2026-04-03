package application

import (
	"context"
	"testing"

	"github.com/blytz-site/control-plane/internal/domain"
	"github.com/blytz-site/control-plane/internal/infrastructure/persistence/memory"
)

func TestAdminServiceListsJobsAndAuditEvents(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.CreateProvisionJob(context.Background(), domain.ProvisionJob{ID: "job_1", SiteID: "site_1", Status: domain.ProvisionJobStatusPending})
	_, _ = store.CreateAuditEvent(context.Background(), domain.AuditEvent{ID: "audit_1", EntityType: domain.AuditEntityTypeSite, EntityID: "site_1", Action: domain.AuditActionCreateSite, Outcome: domain.AuditOutcomeSuccess, Summary: "created"})

	service := NewAdminService(store, store)
	jobs, err := service.ListJobs(context.Background())
	if err != nil {
		t.Fatalf("expected no error listing jobs, got %v", err)
	}
	auditEvents, err := service.ListAuditEvents(context.Background())
	if err != nil {
		t.Fatalf("expected no error listing audit events, got %v", err)
	}

	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if len(auditEvents) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(auditEvents))
	}
}
