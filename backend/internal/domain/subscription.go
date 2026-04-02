package domain

const (
	SubscriptionStatusTrialing          = "trialing"
	SubscriptionStatusActive            = "active"
	SubscriptionStatusPastDue           = "past_due"
	SubscriptionStatusCancelled         = "cancelled"
	SubscriptionStatusIncomplete        = "incomplete"
	SubscriptionStatusIncompleteExpired = "incomplete_expired"
)

type Subscription struct {
	ID                   string `json:"id"`
	UserID               string `json:"user_id,omitempty"`
	PlanCode             string `json:"plan_code"`
	CurrencyCode         string `json:"currency_code"`
	UnitPriceMinor       int64  `json:"unit_price_minor"`
	StripeCustomerID     string `json:"stripe_customer_id,omitempty"`
	StripeSubscriptionID string `json:"stripe_subscription_id,omitempty"`
	Status               string `json:"status"`
	CurrentPeriodStart   int64  `json:"current_period_start,omitempty"`
	CurrentPeriodEnd     int64  `json:"current_period_end,omitempty"`
	CancelAtPeriodEnd    bool   `json:"cancel_at_period_end"`
}

func (s Subscription) IsActiveForProvisioning() bool {
	return s.Status == SubscriptionStatusActive || s.Status == SubscriptionStatusTrialing
}
