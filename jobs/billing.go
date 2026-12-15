package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/billing"
)

// SyncStripeCustomer copies a customer's subscription from Stripe after a
// webhook, retrying while Stripe can't be reached.
type SyncStripeCustomer struct {
	CustomerID string
}

func (SyncStripeCustomer) JobOptions() queue.Options {
	return queue.Options{Tries: 5, Backoff: []time.Duration{10 * time.Second, time.Minute, 5 * time.Minute}}
}

func (j SyncStripeCustomer) Handle(ctx context.Context) error {
	_, err := billing.Sync(ctx, j.CustomerID)

	return err
}
