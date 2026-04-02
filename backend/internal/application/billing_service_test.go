package application

import (
	"context"
	"testing"

	"github.com/blytz-site/control-plane/internal/infrastructure/persistence/memory"
)

func TestHandleStripeWebhookRecordsAuditEvent(t *testing.T) {
	store := memory.NewStore()
	service := NewBillingService(store, store)

	event, err := service.HandleStripeWebhook(context.Background(), []byte(`{"id":"evt_123","type":"checkout.session.completed"}`))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if event.ID != "evt_123" {
		t.Fatalf("unexpected webhook id: %q", event.ID)
	}

	auditEvents, err := store.ListAuditEvents(context.Background())
	if err != nil {
		t.Fatalf("expected no error listing audit events, got %v", err)
	}

	if len(auditEvents) != 1 {
		t.Fatalf("expected 1 audit event, got %d", len(auditEvents))
	}
}

func TestHandleStripeWebhookRejectsMissingType(t *testing.T) {
	store := memory.NewStore()
	service := NewBillingService(store, store)

	_, err := service.HandleStripeWebhook(context.Background(), []byte(`{"id":"evt_123"}`))
	if err != ErrMissingWebhookType {
		t.Fatalf("expected ErrMissingWebhookType, got %v", err)
	}
}

func TestHandleStripeWebhookUpsertsSubscription(t *testing.T) {
	store := memory.NewStore()
	service := NewBillingService(store, store)

	_, err := service.HandleStripeWebhook(context.Background(), []byte(`{
		"id":"evt_123",
		"type":"customer.subscription.updated",
		"data":{"object":{
			"id":"sub_123",
			"customer":"cus_123",
			"status":"active",
			"current_period_start":1710000000,
			"current_period_end":1712592000,
			"cancel_at_period_end":false,
			"metadata":{"plan_code":"creator","user_id":"user_123"},
			"items":{"data":[{"price":{"currency":"myr","unit_amount":4900}}]}
		}}
	}`))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	subscription, found, err := store.GetSubscriptionByID(context.Background(), "sub_123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !found {
		t.Fatal("expected subscription to be stored")
	}
	if subscription.UnitPriceMinor != 4900 || subscription.CurrencyCode != "myr" {
		t.Fatalf("unexpected subscription money fields: %+v", subscription)
	}
}
