package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/blytz-site/control-plane/internal/domain"
)

var (
	ErrInvalidWebhookPayload = errors.New("invalid stripe webhook payload")
	ErrMissingWebhookID      = errors.New("missing stripe webhook id")
	ErrMissingWebhookType    = errors.New("missing stripe webhook type")
)

type BillingService struct {
	audit         AuditEventRepository
	subscriptions SubscriptionRepository
}

type stripeWebhookPayload struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID                 string `json:"id"`
			Customer           string `json:"customer"`
			Status             string `json:"status"`
			CurrentPeriodStart int64  `json:"current_period_start"`
			CurrentPeriodEnd   int64  `json:"current_period_end"`
			CancelAtPeriodEnd  bool   `json:"cancel_at_period_end"`
			Metadata           struct {
				PlanCode string `json:"plan_code"`
				UserID   string `json:"user_id"`
			} `json:"metadata"`
			Items struct {
				Data []struct {
					Price struct {
						Currency   string `json:"currency"`
						UnitAmount int64  `json:"unit_amount"`
					} `json:"price"`
				} `json:"data"`
			} `json:"items"`
		} `json:"object"`
	} `json:"data"`
}

func NewBillingService(audit AuditEventRepository, subscriptions SubscriptionRepository) BillingService {
	return BillingService{audit: audit, subscriptions: subscriptions}
}

func (s BillingService) HandleStripeWebhook(ctx context.Context, payload []byte) (domain.StripeWebhookEvent, error) {
	var raw stripeWebhookPayload
	if err := json.Unmarshal(payload, &raw); err != nil {
		return domain.StripeWebhookEvent{}, ErrInvalidWebhookPayload
	}

	event := domain.StripeWebhookEvent{
		ID:   strings.TrimSpace(raw.ID),
		Type: strings.TrimSpace(raw.Type),
	}
	if event.ID == "" {
		return domain.StripeWebhookEvent{}, ErrMissingWebhookID
	}
	if event.Type == "" {
		return domain.StripeWebhookEvent{}, ErrMissingWebhookType
	}

	if err := s.syncSubscriptionIfSupported(ctx, raw); err != nil {
		return domain.StripeWebhookEvent{}, err
	}

	metadata, err := json.Marshal(map[string]string{
		"webhook_id":   event.ID,
		"webhook_type": event.Type,
		"status":       domain.StripeWebhookAcceptedStatus,
	})
	if err != nil {
		return domain.StripeWebhookEvent{}, err
	}

	_, err = s.audit.CreateAuditEvent(ctx, domain.AuditEvent{
		ID:           generateID(),
		ActorType:    domain.AuditActorTypeSystem,
		EntityType:   domain.AuditEntityTypeBilling,
		EntityID:     event.ID,
		Action:       domain.AuditActionStripeWebhook,
		Outcome:      domain.AuditOutcomeSuccess,
		Summary:      "stripe webhook received",
		MetadataJSON: string(metadata),
	})
	if err != nil {
		return domain.StripeWebhookEvent{}, err
	}

	return event, nil
}

func (s BillingService) syncSubscriptionIfSupported(ctx context.Context, payload stripeWebhookPayload) error {
	if payload.Type != "customer.subscription.created" && payload.Type != "customer.subscription.updated" {
		return nil
	}

	object := payload.Data.Object
	if strings.TrimSpace(object.ID) == "" || strings.TrimSpace(object.Metadata.PlanCode) == "" {
		return nil
	}

	currencyCode := ""
	unitPriceMinor := int64(0)
	if len(object.Items.Data) > 0 {
		currencyCode = strings.TrimSpace(strings.ToLower(object.Items.Data[0].Price.Currency))
		unitPriceMinor = object.Items.Data[0].Price.UnitAmount
	}

	_, err := s.subscriptions.UpsertSubscription(ctx, domain.Subscription{
		ID:                   object.ID,
		UserID:               strings.TrimSpace(object.Metadata.UserID),
		PlanCode:             strings.TrimSpace(strings.ToLower(object.Metadata.PlanCode)),
		CurrencyCode:         currencyCode,
		UnitPriceMinor:       unitPriceMinor,
		StripeCustomerID:     strings.TrimSpace(object.Customer),
		StripeSubscriptionID: strings.TrimSpace(object.ID),
		Status:               strings.TrimSpace(object.Status),
		CurrentPeriodStart:   object.CurrentPeriodStart,
		CurrentPeriodEnd:     object.CurrentPeriodEnd,
		CancelAtPeriodEnd:    object.CancelAtPeriodEnd,
	})
	return err
}
