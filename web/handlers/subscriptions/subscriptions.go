// Package subscriptions shows the user's plan on the hosted version.
package subscriptions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	stripe := services.From(r).Stripe
	if !stripe.Enabled() {
		return web.Abort(404)
	}

	user := models.CurrentUser(r)
	sub, err := billing.For(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Billing", inertia.Props{
		"subscription": sub,
		"paid":         sub.Paid(),
		"customer":     user.StripeCustomerID != nil,
	})
}
