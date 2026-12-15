// Package stripewebhooks receives Stripe's events. It checks the signature,
// then queues a sync of the customer the event is about; the event's own data
// is never used.
package stripewebhooks

import (
	"io"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/billing"
	"app/jobs"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return web.Abort(400)
	}

	secret := services.From(r).Stripe.WebhookSecret
	if err := billing.Verify(payload, r.Header.Get("Stripe-Signature"), secret, date.Now(r)); err != nil {
		return web.Abort(400)
	}

	customer, err := billing.CustomerOf(payload)
	if err != nil {
		// Answer 200 anyway: Stripe would retry an event we'll never read.
		slog.WarnContext(r, "Stripe webhook skipped.", "error", err)
	} else if customer != "" {
		if _, err := queue.Dispatch(r, jobs.SyncStripeCustomer{CustomerID: customer}); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]bool{"received": true})
}
