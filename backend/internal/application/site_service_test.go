package application

import (
	"context"
	"testing"

	"github.com/blytz-site/control-plane/internal/domain"
	"github.com/blytz-site/control-plane/internal/infrastructure/persistence/memory"
)

func TestCreateSite(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.UpsertSubscription(context.Background(), domain.Subscription{ID: "sub_123", UserID: "user_123", PlanCode: "creator", Status: domain.SubscriptionStatusActive})
	service := NewSiteService(store, store, store, store, store, "blytz.site")

	result, err := service.CreateSite(context.Background(), domain.CreateSiteInput{
		Name:           "Kedai Nur",
		Slug:           "kedai-nur",
		PlanCode:       "creator",
		SubscriptionID: "sub_123",
		Template:       "marketing",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	site := result.Site

	if site.TemplateCode != "marketing" {
		t.Fatalf("expected marketing template, got %q", site.TemplateCode)
	}

	if site.SiteURL != "https://kedai-nur.blytz.site" {
		t.Fatalf("unexpected site url: %q", site.SiteURL)
	}

	if site.Status != domain.SiteStatusRequested {
		t.Fatalf("unexpected site status: %q", site.Status)
	}

	if result.ProvisionJob.SiteID != site.ID {
		t.Fatalf("expected provision job to reference site %q, got %q", site.ID, result.ProvisionJob.SiteID)
	}

	if result.ProvisionJob.Status != domain.ProvisionJobStatusPending {
		t.Fatalf("unexpected provision job status: %q", result.ProvisionJob.Status)
	}
}

func TestCreateSiteRejectsUnknownTemplate(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.UpsertSubscription(context.Background(), domain.Subscription{ID: "sub_123", UserID: "user_123", PlanCode: "creator", Status: domain.SubscriptionStatusActive})
	service := NewSiteService(store, store, store, store, store, "blytz.site")

	_, err := service.CreateSite(context.Background(), domain.CreateSiteInput{
		Name:           "Kedai Nur",
		Slug:           "kedai-nur",
		PlanCode:       "creator",
		SubscriptionID: "sub_123",
		Template:       "unknown",
	})
	if err != ErrTemplateNotFound {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}
}

func TestCreateSiteRequiresActiveSubscription(t *testing.T) {
	store := memory.NewStore()
	_, _ = store.UpsertSubscription(context.Background(), domain.Subscription{ID: "sub_123", UserID: "user_123", PlanCode: "creator", Status: domain.SubscriptionStatusCancelled})
	service := NewSiteService(store, store, store, store, store, "blytz.site")

	_, err := service.CreateSite(context.Background(), domain.CreateSiteInput{
		Name:           "Kedai Nur",
		Slug:           "kedai-nur",
		PlanCode:       "creator",
		SubscriptionID: "sub_123",
		Template:       "marketing",
	})
	if err != ErrSubscriptionNotActive {
		t.Fatalf("expected ErrSubscriptionNotActive, got %v", err)
	}
}
