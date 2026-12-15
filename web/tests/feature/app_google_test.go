package feature_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/handlers/api/socialsessions"
	"app/tests"
)

const verifier = "a-long-random-secret-the-app-keeps-to-itself"

func challenge() string {
	sum := sha256.Sum256([]byte(verifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// appGoogleSignIn walks the browser part of an app's Google sign-in and
// returns the query the server sent back to the app.
func appGoogleSignIn(t *testing.T, client *laraveltest.Client, profile *social.Profile) url.Values {
	t.Helper()
	google := client.FakeSocial(social.Google, profile).WithoutRedirects()

	start := url.Values{"app": {"1"}, "challenge": {challenge()}, "device_name": {"Pixel"}}
	google.Get("/auth/google/redirect?" + start.Encode()).AssertRedirect("https://social.fake/google/authorize")
	location := google.Get("/auth/google/callback").Header.Get("Location")
	if !strings.HasPrefix(location, socialsessions.AppURL+"?") {
		t.Fatalf("want a redirect to the app, got %q", location)
	}
	query, err := url.ParseQuery(strings.TrimPrefix(location, socialsessions.AppURL+"?"))
	if err != nil {
		t.Fatal(err)
	}

	return query
}

func TestTheAppsCanSignInWithGoogle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	code := appGoogleSignIn(t, client, &social.Profile{ID: "g-1", Email: user.Email, EmailVerified: true}).Get("code")

	client.PostJSON("/api/v1/sessions/social", map[string]any{"code": code, "verifier": verifier}).
		AssertCreated().
		AssertJSONPath("user.email", user.Email)
	client.AssertDatabaseCount("api_tokens", 1)

	// A code works once.
	client.PostJSON("/api/v1/sessions/social", map[string]any{"code": code, "verifier": verifier}).
		AssertInvalid("code")
}

func TestAGoogleCodeNeedsTheAppsSecret(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	code := appGoogleSignIn(t, client, &social.Profile{ID: "g-2", Email: user.Email, EmailVerified: true}).Get("code")

	client.PostJSON("/api/v1/sessions/social", map[string]any{"code": code, "verifier": "someone else"}).
		AssertInvalid("code")
	client.AssertDatabaseCount("api_tokens", 0)
}

func TestGoogleSignInTellsTheAppWhatWentWrong(t *testing.T) {
	client := tests.New(t)

	query := appGoogleSignIn(t, client, &social.Profile{ID: "g-3", Email: "x@example.com"})

	if query.Get("code") != "" || query.Get("error") == "" {
		t.Fatalf("want an error and no code, got %v", query)
	}
}

func TestSuspendedAccountsCantSignInToTheAppsWithGoogle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, suspended)

	query := appGoogleSignIn(t, client, &social.Profile{ID: "g-4", Email: user.Email, EmailVerified: true})

	if query.Get("code") != "" {
		t.Fatalf("want no code for a suspended account, got %v", query)
	}
}
