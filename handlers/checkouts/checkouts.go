// Package checkouts starts Stripe Checkout, and finishes it when Stripe sends
// the user back.
package checkouts

import (
	"log/slog"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/i18n"
	"app/models"
	"app/services"
)

type NewCheckout struct {
	Interval string `json:"interval"`
}

func (f *NewCheckout) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Interval, rule.Required, rule.In("monthly", "annually")))
}

func Store(r *web.Request) *web.Response {
	if !services.From(r).Stripe.Enabled() {
		return web.Abort(404)
	}
	form, err := r.Validate[NewCheckout]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if sub, err := billing.For(r, user); err != nil {
		return web.Fail(err)
	} else if sub.Paid() {
		// Already subscribed: changing plan happens in the portal.
		return web.RedirectRoute("subscription.show")
	}

	checkout, err := billing.Checkout(r, user, form.Interval, urls.To(r, "/billing/checkout"), urls.To(r, "/settings/billing"))
	if err != nil {
		slog.ErrorContext(r, "Stripe request failed.", "error", err)
		inertia.Flash(r, "error", i18n.T(r).BillingUnavailable)

		return web.RedirectRoute("subscription.show")
	}

	return inertia.Location(checkout)
}

// Show is where Stripe sends the user after paying. The webhook may not have
// arrived yet, so sync now rather than show a stale plan.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.StripeCustomerID == nil {
		return web.RedirectRoute("subscription.show")
	}

	sub, err := billing.Sync(r, *user.StripeCustomerID)
	if err != nil {
		return web.Fail(err)
	}
	if sub.Paid() {
		inertia.Flash(r, "subscribed", true)
	}

	return web.RedirectRoute("subscription.show")
}
