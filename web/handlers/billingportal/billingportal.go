// Package billingportal opens Stripe's customer portal: change plan, update
// the card, download invoices or cancel.
package billingportal

import (
	"log/slog"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/billing"
	"app/i18n"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	if !services.From(r).Stripe.Enabled() {
		return web.Abort(404)
	}

	portal, err := billing.Portal(r, models.CurrentUser(r), urls.To(r, "/settings/billing"))
	if err != nil {
		slog.ErrorContext(r, "Stripe request failed.", "error", err)
		inertia.Flash(r, "error", i18n.T(r).BillingUnavailable)

		return web.RedirectRoute("subscription.show")
	}

	return inertia.Location(portal)
}
