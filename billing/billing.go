// Package billing sells the hosted version with Stripe, following Theo
// Browne's stripe-recommendations: the customer exists before checkout, and a
// single Sync function copies a customer's subscription from Stripe. The
// success page and every webhook call Sync, so no event payload is trusted
// and no ordering of events can leave the app out of step with Stripe.
package billing

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// ErrDisabled means this installation doesn't sell anything: STRIPE_SECRET_KEY
// or the price IDs aren't set.
var ErrDisabled = errors.New("billing: Stripe is not configured (set STRIPE_SECRET_KEY, STRIPE_PRICE_MONTHLY and STRIPE_PRICE_ANNUALLY)")

// ErrUnknownInterval is returned for an interval other than monthly or annually.
var ErrUnknownInterval = errors.New("billing: unknown billing interval")

// Customer returns the user's Stripe customer, creating it the first time.
// The idempotency key makes two checkouts started at once share one customer.
func Customer(ctx context.Context, user *models.User) (string, error) {
	if user.StripeCustomerID != nil {
		return *user.StripeCustomerID, nil
	}

	stripe := services.From(ctx).Stripe
	res, err := stripe.API.
		Header("Idempotency-Key", "customer-for-user-"+strconv.FormatInt(user.ID, 10)).
		Form(url.Values{
			"email":             {user.Email},
			"name":              {user.Name},
			"metadata[user_id]": {strconv.FormatInt(user.ID, 10)},
		}).
		Post(ctx, "/customers")
	if err != nil {
		return "", err
	}
	customer, err := res.JSON[struct {
		ID string `json:"id"`
	}]()
	if err != nil {
		return "", err
	}
	if customer.ID == "" {
		return "", errors.New("billing: Stripe returned no customer ID")
	}

	if _, err := db.Exec(ctx, "update users set stripe_customer_id = ? where id = ? and stripe_customer_id is null", customer.ID, user.ID); err != nil {
		return "", err
	}
	stored, err := model.Query[models.User]().Find(ctx, user.ID)
	if err != nil {
		return "", err
	}
	user.StripeCustomerID = stored.StripeCustomerID

	return *stored.StripeCustomerID, nil
}

// Checkout starts Stripe Checkout for the Cloud plan and returns its URL.
func Checkout(ctx context.Context, user *models.User, interval, successURL, cancelURL string) (string, error) {
	stripe := services.From(ctx).Stripe
	if !stripe.Enabled() {
		return "", ErrDisabled
	}
	price, ok := stripe.Prices[interval]
	if !ok {
		return "", ErrUnknownInterval
	}

	customer, err := Customer(ctx, user)
	if err != nil {
		return "", err
	}

	res, err := stripe.API.Form(url.Values{
		"mode":                                 {"subscription"},
		"customer":                             {customer},
		"client_reference_id":                  {strconv.FormatInt(user.ID, 10)},
		"line_items[0][price]":                 {price},
		"line_items[0][quantity]":              {"1"},
		"allow_promotion_codes":                {"true"},
		"subscription_data[metadata][user_id]": {strconv.FormatInt(user.ID, 10)},
		"success_url":                          {successURL},
		"cancel_url":                           {cancelURL},
	}).Post(ctx, "/checkout/sessions")
	if err != nil {
		return "", err
	}
	session, err := res.JSON[struct {
		URL string `json:"url"`
	}]()

	return session.URL, err
}

// Portal returns a Stripe customer portal URL, where the user changes plan,
// updates their card, sees invoices or cancels.
func Portal(ctx context.Context, user *models.User, returnURL string) (string, error) {
	if !services.From(ctx).Stripe.Enabled() {
		return "", ErrDisabled
	}
	customer, err := Customer(ctx, user)
	if err != nil {
		return "", err
	}

	res, err := services.From(ctx).Stripe.API.Form(url.Values{
		"customer":   {customer},
		"return_url": {returnURL},
	}).Post(ctx, "/billing_portal/sessions")
	if err != nil {
		return "", err
	}
	session, err := res.JSON[struct {
		URL string `json:"url"`
	}]()

	return session.URL, err
}

type stripeSubscription struct {
	ID                string `json:"id"`
	Status            string `json:"status"`
	CancelAtPeriodEnd bool   `json:"cancel_at_period_end"`
	// Before API version 2025-03-31 the period was on the subscription.
	CurrentPeriodEnd int64 `json:"current_period_end"`
	Items            struct {
		Data []struct {
			CurrentPeriodEnd int64 `json:"current_period_end"`
			Price            struct {
				ID        string `json:"id"`
				Recurring *struct {
					Interval string `json:"interval"`
				} `json:"recurring"`
			} `json:"price"`
		} `json:"data"`
	} `json:"items"`
	DefaultPaymentMethod *struct {
		Card *struct {
			Brand string `json:"brand"`
			Last4 string `json:"last4"`
		} `json:"card"`
	} `json:"default_payment_method"`
}

// Sync copies the customer's latest subscription from Stripe into the
// subscriptions table, and returns it. It's the only code that writes there.
func Sync(ctx context.Context, customerID string) (models.Subscription, error) {
	user, err := model.Query[models.User]().WhereEq("stripe_customer_id", customerID).First(ctx)
	if db.IsNotFound(err) {
		// A customer made outside the app, or for another app on the account.
		return models.Subscription{}, nil
	}
	if err != nil {
		return models.Subscription{}, err
	}

	res, err := services.From(ctx).Stripe.API.Query(url.Values{
		"customer": {customerID},
		"status":   {"all"},
		"limit":    {"1"},
		"expand[]": {"data.default_payment_method"},
	}).Get(ctx, "/subscriptions")
	if err != nil {
		return models.Subscription{}, err
	}
	list, err := res.JSON[struct {
		Data []stripeSubscription `json:"data"`
	}]()
	if err != nil {
		return models.Subscription{}, err
	}

	sub := models.Subscription{UserID: user.ID, StripeCustomerID: customerID, Status: models.NoSubscription}
	if len(list.Data) > 0 {
		s := list.Data[0]
		sub.StripeSubscriptionID = &s.ID
		sub.Status = models.SubscriptionStatus(s.Status)
		sub.CancelAtPeriodEnd = s.CancelAtPeriodEnd
		end := s.CurrentPeriodEnd
		if len(s.Items.Data) > 0 {
			item := s.Items.Data[0]
			sub.PriceID = &item.Price.ID
			if item.Price.Recurring != nil {
				sub.Interval = &item.Price.Recurring.Interval
			}
			if item.CurrentPeriodEnd != 0 {
				end = item.CurrentPeriodEnd
			}
		}
		if end != 0 {
			sub.CurrentPeriodEnd = new(time.Unix(end, 0).UTC())
		}
		if pm := s.DefaultPaymentMethod; pm != nil && pm.Card != nil {
			sub.CardBrand = &pm.Card.Brand
			sub.CardLast4 = &pm.Card.Last4
		}
	}

	return sub, save(ctx, &sub)
}

func save(ctx context.Context, sub *models.Subscription) error {
	_, err := db.Exec(ctx, `insert into subscriptions
		(user_id, stripe_customer_id, stripe_subscription_id, status, price_id, interval, current_period_end, cancel_at_period_end, card_brand, card_last4, created_at, updated_at)
		values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, now(), now())
		on conflict (user_id) do update set
			stripe_customer_id = excluded.stripe_customer_id,
			stripe_subscription_id = excluded.stripe_subscription_id,
			status = excluded.status,
			price_id = excluded.price_id,
			interval = excluded.interval,
			current_period_end = excluded.current_period_end,
			cancel_at_period_end = excluded.cancel_at_period_end,
			card_brand = excluded.card_brand,
			card_last4 = excluded.card_last4,
			updated_at = now()`,
		sub.UserID, sub.StripeCustomerID, sub.StripeSubscriptionID, sub.Status, sub.PriceID, sub.Interval,
		sub.CurrentPeriodEnd, sub.CancelAtPeriodEnd, sub.CardBrand, sub.CardLast4)

	return err
}

// For returns the user's subscription, or one with status none.
func For(ctx context.Context, user *models.User) (models.Subscription, error) {
	sub, err := model.Query[models.Subscription]().WhereEq("user_id", user.ID).First(ctx)
	if db.IsNotFound(err) {
		return models.Subscription{UserID: user.ID, Status: models.NoSubscription}, nil
	}

	return sub, err
}
