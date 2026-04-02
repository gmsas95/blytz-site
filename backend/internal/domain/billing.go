package domain

const (
	AuditEntityTypeBilling      = "billing"
	AuditActionStripeWebhook    = "billing.stripe_webhook_received"
	StripeWebhookAcceptedStatus = "accepted"
)

type StripeWebhookEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}
