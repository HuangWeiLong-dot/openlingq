package models

import "time"

// SubscriptionStatus is Stripe's subscription status, or none when the
// customer has never subscribed.
type SubscriptionStatus string

const (
	NoSubscription    SubscriptionStatus = "none"
	Active            SubscriptionStatus = "active"
	Trialing          SubscriptionStatus = "trialing"
	PastDue           SubscriptionStatus = "past_due"
	Canceled          SubscriptionStatus = "canceled"
	Unpaid            SubscriptionStatus = "unpaid"
	Incomplete        SubscriptionStatus = "incomplete"
	IncompleteExpired SubscriptionStatus = "incomplete_expired"
	Paused            SubscriptionStatus = "paused"
)

// Subscription mirrors a customer's latest Stripe subscription.
type Subscription struct {
	ID                   int64              `json:"-"`
	UserID               int64              `json:"-"`
	StripeCustomerID     string             `json:"-"`
	StripeSubscriptionID *string            `json:"-"`
	Status               SubscriptionStatus `json:"status"`
	PriceID              *string            `json:"-"`
	Interval             *string            `json:"interval"`
	CurrentPeriodEnd     *time.Time         `json:"current_period_end"`
	CancelAtPeriodEnd    bool               `json:"cancel_at_period_end"`
	CardBrand            *string            `json:"card_brand"`
	CardLast4            *string            `json:"card_last4"`
	CreatedAt            time.Time          `json:"-"`
	UpdatedAt            time.Time          `json:"-"`
}

// Paid reports whether the subscription currently gives access: past_due
// still does, while Stripe retries the payment.
func (s Subscription) Paid() bool {
	return s.Status == Active || s.Status == Trialing || s.Status == PastDue
}
