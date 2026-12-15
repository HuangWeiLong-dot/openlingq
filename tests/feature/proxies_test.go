package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func withGoogle(with ...laraveltest.Option) []laraveltest.Option {
	return append(with, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret"}))
}

// behindProxy sends requests as Caddy or nginx on the same machine would.
func behindProxy(client *laraveltest.Client, visitor string) *laraveltest.Client {
	return client.WithIP("127.0.0.1").
		WithHeader("X-Forwarded-For", visitor).
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-Host", "openlingq.example.org")
}

func googleCallbackAndCookie(t *testing.T, client *laraveltest.Client) (string, bool) {
	t.Helper()

	res := client.WithoutRedirects().Get("/auth/google/redirect").AssertFound()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	cookie := res.Cookie(config.From(client.Context()).Session.Cookie)
	if cookie == nil {
		t.Fatal("no session cookie")
	}

	return location.Query().Get("redirect_uri"), cookie.Secure
}

func TestALocalProxyGivesTheVisitorsSchemeAndHost(t *testing.T) {
	client := tests.New(t, withGoogle()...)

	callback, secure := googleCallbackAndCookie(t, behindProxy(client, "203.0.113.9"))
	if callback != "https://openlingq.example.org/auth/google/callback" || !secure {
		t.Errorf("callback = %q, secure cookie = %v", callback, secure)
	}
}

func TestForwardedHeadersFromUntrustedAddressesAreIgnored(t *testing.T) {
	client := tests.New(t, withGoogle()...)
	spoofed := client.WithHeader("X-Forwarded-Proto", "https").WithHeader("X-Forwarded-Host", "evil.example")

	callback, secure := googleCallbackAndCookie(t, spoofed)
	if callback != "http://example.com/auth/google/callback" || secure {
		t.Errorf("callback = %q, secure cookie = %v", callback, secure)
	}
}

func TestTrustedProxiesCanBeTurnedOff(t *testing.T) {
	client := tests.New(t, withGoogle(laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "none"}))...)

	callback, secure := googleCallbackAndCookie(t, behindProxy(client, "203.0.113.9"))
	if callback != "http://example.com/auth/google/callback" || secure {
		t.Errorf("callback = %q, secure cookie = %v", callback, secure)
	}
}

func TestFailedSignInsBehindAProxyOnlyLockOutTheirOwnAddress(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	attacker := behindProxy(client, "203.0.113.9")

	for range 5 {
		attacker.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	}
	attacker.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many sign-in attempts")

	behindProxy(client.NewBrowser(), "198.51.100.7").
		Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestCheckoutReturnsToThePublicHTTPSAddress(t *testing.T) {
	client := withStripe(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	stripe := httpclienttest.New(client).
		Respond("api.stripe.com/v1/customers", httpclienttest.JSON(map[string]any{"id": "cus_123"})).
		Respond("api.stripe.com/v1/checkout/sessions", httpclienttest.JSON(map[string]any{"url": "https://checkout.stripe.com/c/pay/cs_test_1"})).
		PreventStrayRequests()

	behindProxy(client.ActingAs(&user), "203.0.113.9").WithHeader("X-Inertia", "true").
		Post("/billing/checkout", url.Values{"interval": {"monthly"}}).
		AssertConflict()

	stripe.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "https://api.stripe.com/v1/checkout/sessions" &&
			req.Data()["success_url"] == "https://openlingq.example.org/billing/checkout" &&
			req.Data()["cancel_url"] == "https://openlingq.example.org/settings/billing"
	})
}
