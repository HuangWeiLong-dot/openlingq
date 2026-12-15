package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsSeeTheAuthPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestGuestsAreSentToSignInFromTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestSignedInUsersSkipTheAuthPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestPeopleCanSignUpWithANameEmailAndPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":     {"Ada Lovelace"},
		"email":    {"Ada@Example.com"},
		"password": {"correct-horse"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "Ada Lovelace", "email": "ada@example.com"})
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.name", "Ada Lovelace")
}

func TestSignUpRequiresAName(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"email":    {"ada@example.com"},
		"password": {"correct-horse"},
	}).AssertInvalid("name").AssertGuest()
}

func TestSignUpRejectsATakenEmailAndAShortPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":     {"Someone"},
		"email":    {user.Email},
		"password": {"short"},
	}).AssertInvalid("email", "password").AssertGuest()
}

func TestUsersCanSignInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestSignInFailsWithTheWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestSignInIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many sign-in attempts").
		AssertGuest()
}

func TestPeopleCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Name:          "Grace Hopper",
		Email:         "grace@example.com",
		EmailVerified: true,
	})

	google.Get("/auth/google/redirect").AssertRedirect("https://social.fake/google/authorize")
	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK().AssertProp("auth.user.name", "Grace Hopper")
	client.AssertDatabaseHas("users", db.Values{"email": "grace@example.com", "provider_id": "google-123"})
}

func TestGoogleLinksAnExistingAccountByVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-456", Email: user.Email, EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "provider": "google", "provider_id": "google-456"})
}

func TestGoogleUnlinkedUnverifiedAccountsLoseTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.FakeSocial(social.Google, &social.Profile{ID: "google-789", Email: user.Email, EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "password": nil})
}

func TestGoogleWithoutAVerifiedEmailIsRefused(t *testing.T) {
	client := tests.New(t)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-000", Email: "x@example.com"}).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"email": "x@example.com"})
}

func TestCancellingGoogleReturnsToSignIn(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.Google).Get("/auth/google/callback").AssertRedirect("/login")
}

func TestPagesOfferGoogleOnlyWhenConfigured(t *testing.T) {
	tests.New(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "", "GOOGLE_CLIENT_SECRET": ""})).
		Get("/login").AssertProp("auth.providers.google", false)

	tests.New(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "id", "GOOGLE_CLIENT_SECRET": "secret"})).
		Get("/login").AssertProp("auth.providers.google", true)
}

func TestTheUserPropHidesSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Ada" })

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("auth.user.name", "Ada").
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token").
		AssertPropMissing("auth.user.provider_id")
}

func closedRegistration(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"REGISTRATION_ENABLED": "false"}))
}

func TestPagesKnowWhetherRegistrationIsOpen(t *testing.T) {
	tests.New(t).Get("/login").AssertProp("auth.registration", true)
	closedRegistration(t).Get("/login").AssertProp("auth.registration", false)
}

func TestClosedRegistrationSendsPeopleToSignIn(t *testing.T) {
	client := closedRegistration(t)

	client.Get("/register").
		AssertRedirect("/login").
		AssertFlash("error", "Sign-ups are closed on this server. Ask its administrator for an account.")
	client.Post("/register", url.Values{
		"name":     {"Ada Lovelace"},
		"email":    {"ada@example.com"},
		"password": {"correct-horse"},
	}).AssertRedirect("/login").AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"email": "ada@example.com"})
}

func TestClosedRegistrationStopsGoogleCreatingAccounts(t *testing.T) {
	client := closedRegistration(t)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: "grace@example.com", EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"email": "grace@example.com"})
}

func TestClosedRegistrationStillLetsMembersSignInWithGoogle(t *testing.T) {
	client := closedRegistration(t)
	linked := client.Create(factories.User, func(u *models.User) {
		u.Provider = new(social.Google)
		u.ProviderID = new("google-1")
	})
	byEmail := client.Create(factories.User)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-1", Email: "other@example.com", EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&linked)
	client.Post("/logout", nil)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-2", Email: byEmail.Email, EmailVerified: true}).
		Get("/auth/google/callback").
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&byEmail)
}
