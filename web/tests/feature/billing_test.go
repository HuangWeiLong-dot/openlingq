package feature_test

import (
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/billing"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

const webhookSecret = "whsec_test"

func withStripe(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{
		"STRIPE_SECRET_KEY":     "sk_test_123",
		"STRIPE_WEBHOOK_SECRET": webhookSecret,
		"STRIPE_PRICE_MONTHLY":  "price_monthly",
		"STRIPE_PRICE_ANNUALLY": "price_annually",
	}))
}

func subscriptionsList(status, interval string, end int64) httpclienttest.Answer {
	return httpclienttest.JSON(map[string]any{"data": []any{map[string]any{
		"id":                   "sub_123",
		"status":               status,
		"cancel_at_period_end": false,
		"items": map[string]any{"data": []any{map[string]any{
			"current_period_end": end,
			"price":              map[string]any{"id": "price_" + interval, "recurring": map[string]any{"interval": interval}},
		}}},
		"default_payment_method": map[string]any{"card": map[string]any{"brand": "visa", "last4": "4242"}},
	}}})
}

func TestBillingStaysHiddenOnSelfHostedInstalls(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/dashboard").AssertProp("billing.enabled", false)
	client.ActingAs(&user).Get("/settings/billing").AssertNotFound()
	client.ActingAs(&user).Post("/billing/checkout", url.Values{"interval": {"monthly"}}).AssertNotFound()
	client.ActingAs(&user).Post("/billing/portal", nil).AssertNotFound()
}

func TestCheckoutCreatesTheCustomerFirstAndKeepsIt(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	stripe := httpclienttest.New(client).
		Respond("api.stripe.com/v1/customers", httpclienttest.JSON(map[string]any{"id": "cus_123"})).
		Respond("api.stripe.com/v1/checkout/sessions", httpclienttest.JSON(map[string]any{"url": "https://checkout.stripe.com/c/pay/cs_test_1"})).
		PreventStrayRequests()

	client.ActingAs(&user).WithHeader("X-Inertia", "true").
		Post("/billing/checkout", url.Values{"interval": {"annually"}}).
		AssertConflict().
		AssertHeader("X-Inertia-Location", "https://checkout.stripe.com/c/pay/cs_test_1")

	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://api.stripe.com/v1/customers" &&
			req.HasHeader("Authorization", "Bearer sk_test_123") &&
			req.HasHeader("Idempotency-Key", "customer-for-user-"+itoa(user.ID)) &&
			req.Data()["email"] == user.Email &&
			req.Data()["metadata[user_id]"] == itoa(user.ID)
	})
	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		data := req.Data()
		return req.URL == "https://api.stripe.com/v1/checkout/sessions" &&
			data["customer"] == "cus_123" &&
			data["mode"] == "subscription" &&
			data["line_items[0][price]"] == "price_annually" &&
			data["success_url"] == "http://example.com/billing/checkout"
	})
	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "stripe_customer_id": "cus_123"})

	user, _ = model.Query[models.User]().Find(client.Context(), user.ID)
	client.ActingAs(&user).WithHeader("X-Inertia", "true").
		Post("/billing/checkout", url.Values{"interval": {"monthly"}}).
		AssertConflict()
	stripe.AssertSentCount(3)
}

func TestCheckoutNeedsAKnownInterval(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).PreventStrayRequests()

	client.ActingAs(&user).Post("/billing/checkout", url.Values{"interval": {"weekly"}}).AssertInvalid("interval")
}

func TestSubscribersAreSentToTheirPlanInsteadOfASecondCheckout(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish), func(u *models.User) { u.StripeCustomerID = new("cus_123") })
	model.Create(client.Context(), &models.Subscription{UserID: user.ID, StripeCustomerID: "cus_123", Status: models.Active})
	httpclienttest.New(client).PreventStrayRequests()

	client.ActingAs(&user).WithoutRedirects().
		Post("/billing/checkout", url.Values{"interval": {"monthly"}}).
		AssertRedirect("/settings/billing")
}

func TestReturningFromCheckoutSyncsTheSubscriptionBeforeTheWebhook(t *testing.T) {
	client := withStripe(t).Freeze()
	user := client.Create(factories.User.State(factories.StudyingSpanish), func(u *models.User) { u.StripeCustomerID = new("cus_123") })
	end := client.Now().Add(365 * 24 * time.Hour).Truncate(time.Second)
	stripe := httpclienttest.New(client).
		Respond("api.stripe.com/v1/subscriptions*", subscriptionsList("active", "year", end.Unix())).
		PreventStrayRequests()

	client.ActingAs(&user).Get("/billing/checkout").
		AssertInertia("Settings/Billing").
		AssertFlash("subscribed", true).
		AssertProp("paid", true).
		AssertProp("subscription.status", "active").
		AssertProp("subscription.interval", "year").
		AssertProp("subscription.card_last4", "4242").
		AssertProp("billing.paid", true)

	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		q, _ := url.Parse(req.URL)
		return q.Query().Get("customer") == "cus_123" && q.Query().Get("status") == "all" &&
			q.Query().Get("expand[]") == "data.default_payment_method"
	})
	sub, _ := model.Query[models.Subscription]().WhereEq("user_id", user.ID).Sole(client.Context())
	if !sub.CurrentPeriodEnd.Equal(end) || *sub.StripeSubscriptionID != "sub_123" {
		t.Errorf("subscription = %+v", sub)
	}
}

func TestTheBillingPageOffersBothPlansBeforeSubscribing(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/settings/billing").
		AssertInertia("Settings/Billing").
		AssertProp("subscription.status", "none").
		AssertProp("paid", false).
		AssertProp("customer", false)
}

func TestThePortalOpensForTheUsersCustomer(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish), func(u *models.User) { u.StripeCustomerID = new("cus_123") })
	stripe := httpclienttest.New(client).
		Respond("api.stripe.com/v1/billing_portal/sessions", httpclienttest.JSON(map[string]any{"url": "https://billing.stripe.com/p/session/test_1"})).
		PreventStrayRequests()

	client.ActingAs(&user).WithoutRedirects().Post("/billing/portal", nil).
		AssertRedirect("https://billing.stripe.com/p/session/test_1")

	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Data()["customer"] == "cus_123" && req.Data()["return_url"] == "http://example.com/settings/billing"
	})
}

func stripeEvent(t *testing.T, kind, customer string) []byte {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"id":   "evt_1",
		"type": kind,
		"data": map[string]any{"object": map[string]any{"id": "obj_1", "customer": customer}},
	})
	if err != nil {
		t.Fatal(err)
	}

	return payload
}

func TestWebhooksQueueASyncOfTheEventsCustomer(t *testing.T) {
	client := withStripe(t)
	queued := queuetest.New(client)
	payload := stripeEvent(t, "customer.subscription.updated", "cus_123")

	client.WithHeader("Stripe-Signature", billing.Sign(payload, webhookSecret, client.Now())).
		PostBody("/stripe/webhook", "application/json", payload).
		AssertOK().
		AssertJSON(map[string]any{"received": true})

	queued.AssertPushed(func(job queuetest.Job[jobs.SyncStripeCustomer]) bool { return job.Job.CustomerID == "cus_123" })
}

func TestWebhooksIgnoreEventsThatDontChangeASubscription(t *testing.T) {
	client := withStripe(t)
	queued := queuetest.New(client)
	payload := stripeEvent(t, "customer.created", "cus_123")

	client.WithHeader("Stripe-Signature", billing.Sign(payload, webhookSecret, client.Now())).
		PostBody("/stripe/webhook", "application/json", payload).
		AssertOK()

	queued.AssertNothingPushed()
}

func TestWebhooksWithABadSignatureAreRefused(t *testing.T) {
	client := withStripe(t)
	queued := queuetest.New(client)
	payload := stripeEvent(t, "invoice.paid", "cus_123")

	client.WithHeader("Stripe-Signature", billing.Sign(payload, "whsec_wrong", client.Now())).
		PostBody("/stripe/webhook", "application/json", payload).
		AssertBadRequest()
	client.WithHeader("Stripe-Signature", billing.Sign(payload, webhookSecret, client.Now().Add(-10*time.Minute))).
		PostBody("/stripe/webhook", "application/json", payload).
		AssertBadRequest()
	client.PostBody("/stripe/webhook", "application/json", payload).AssertBadRequest()

	queued.AssertNothingPushed()
}

func TestSyncingRecordsCancellationsAndCustomersWithoutSubscriptions(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish), func(u *models.User) { u.StripeCustomerID = new("cus_123") })
	stripe := httpclienttest.New(client)

	stripe.Respond("api.stripe.com/v1/subscriptions*", subscriptionsList("canceled", "month", client.Now().Unix()))
	client.Attempt(jobs.SyncStripeCustomer{CustomerID: "cus_123"}).AssertSucceeded()
	client.AssertDatabaseHas("subscriptions", map[string]any{"user_id": user.ID, "status": "canceled", "interval": "month"})

	client.ActingAs(&user).Get("/settings/billing").AssertProp("paid", false)
}

func TestSyncingIgnoresCustomersFromElsewhere(t *testing.T) {
	client := withStripe(t)
	httpclienttest.New(client).PreventStrayRequests()

	client.Attempt(jobs.SyncStripeCustomer{CustomerID: "cus_unknown"}).AssertSucceeded()
	client.AssertDatabaseCount("subscriptions", 0)
}

func TestStripeOutagesSendTheUserBackWithAnError(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish), func(u *models.User) { u.StripeCustomerID = new("cus_123") })
	httpclienttest.New(client).Respond("api.stripe.com/*", httpclienttest.Status(503))

	client.ActingAs(&user).Post("/billing/checkout", url.Values{"interval": {"monthly"}}).
		AssertInertia("Settings/Billing").
		AssertFlash("error", "We couldn't reach Stripe. Please try again in a moment.")
	client.ActingAs(&user).Post("/billing/portal", nil).
		AssertInertia("Settings/Billing").
		AssertFlash("error", "We couldn't reach Stripe. Please try again in a moment.")
}

func TestPricesComeFromStripeAndAreCached(t *testing.T) {
	client := withStripe(t)
	stripe := httpclienttest.New(client).
		Respond("api.stripe.com/v1/prices/price_monthly", httpclienttest.JSON(map[string]any{"id": "price_monthly", "unit_amount": 1500, "currency": "usd"})).
		Respond("api.stripe.com/v1/prices/price_annually", httpclienttest.JSON(map[string]any{"id": "price_annually", "unit_amount": 12000, "currency": "usd"})).
		PreventStrayRequests()

	client.Get("/pricing").AssertOK().
		AssertProp("billing.prices.monthly", map[string]any{"amount": 1500, "currency": "USD"}).
		AssertProp("billing.prices.annually", map[string]any{"amount": 12000, "currency": "USD"})
	client.Get("/").AssertProp("billing.prices.monthly.amount", 1500)

	stripe.AssertSentCount(2)
	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "GET" && req.HasHeader("Authorization", "Bearer sk_test_123")
	})
}

func TestPagesKeepTheirBuiltInPricesWhenStripeIsDown(t *testing.T) {
	client := withStripe(t)
	httpclienttest.New(client).Respond("api.stripe.com/*", httpclienttest.Status(500))

	client.Get("/pricing").AssertOK().AssertProp("billing.enabled", true).AssertPropMissing("billing.prices")
}

func TestSelfHostedInstallsShareNoPrices(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).PreventStrayRequests()

	client.Get("/pricing").AssertOK().AssertPropMissing("billing.prices")
}
