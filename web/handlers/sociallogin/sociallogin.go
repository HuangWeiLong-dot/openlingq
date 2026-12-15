// Package sociallogin signs users in, and up, with an OAuth provider such as
// Google.
package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/api/socialsessions"
	"app/i18n"
	"app/models"
	"app/services"
)

// Redirect sends the user to the provider. Google always shows its account
// chooser, so people with several accounts pick the right one.
func Redirect(r *web.Request) *web.Response {
	if !signsIn(r) {
		return web.Abort(http.StatusNotFound)
	}
	socialsessions.Begin(r)

	return social.RedirectWith(r, social.Provider(r.PathValue("provider")), social.Options{
		Params: url.Values{"prompt": {"select_account"}},
	})
}

// Callback receives the user back from the provider, finds or creates their
// account, and signs them in.
func Callback(r *web.Request) *web.Response {
	if !signsIn(r) {
		return web.Abort(http.StatusNotFound)
	}
	app, fromApp := socialsessions.Pending(r)
	fail := func(message string) *web.Response {
		if fromApp {
			return socialsessions.Fail(message)
		}
		inertia.Flash(r, "error", message)

		return web.RedirectRoute("login")
	}

	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		if fromApp {
			return socialsessions.Fail("")
		}

		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := findOrCreateUser(r, profile)
	if errors.Is(err, errRegistrationClosed) {
		return fail(i18n.T(r).RegistrationClosed)
	}
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return fail(i18n.T(r).SocialEmailMissing)
	}
	if fromApp {
		if user.SuspendedAt != nil {
			return fail(i18n.T(r).AccountSuspended)
		}

		return socialsessions.Finish(r, app, user)
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// signsIn reports whether the request's provider is one people sign in with.
// Discord is only linked to an account from Settings (discordaccounts).
func signsIn(r *web.Request) bool {
	switch social.Provider(r.PathValue("provider")) {
	case social.Google, social.GitHub, social.Microsoft:
		return true
	}

	return false
}

// errRegistrationClosed means the profile matches no account, and the
// install takes no new ones.
var errRegistrationClosed = errors.New("sociallogin: registration is closed")

// findOrCreateUser looks the user up by their provider account first, then
// links an existing account by verified email address, then creates one
// unless registration is closed. It returns nil when the provider gave no
// verified email address.
func findOrCreateUser(ctx context.Context, profile *social.Profile) (*models.User, error) {
	linked, err := model.Query[models.User]().
		Where("provider", "=", profile.Provider).
		Where("provider_id", "=", profile.ID).
		First(ctx)
	if err == nil {
		return &linked, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
	if errors.Is(err, sql.ErrNoRows) && !services.From(ctx).Registration {
		return nil, errRegistrationClosed
	}
	if errors.Is(err, sql.ErrNoRows) {
		now := date.Now(ctx)
		user = models.User{
			Name:            cmp.Or(profile.Name, email),
			Email:           email,
			EmailVerifiedAt: &now,
			Provider:        &profile.Provider,
			ProviderID:      &profile.ID,
		}

		return &user, model.Create(ctx, &user)
	}
	if err != nil {
		return nil, err
	}

	// The address was never verified, so whoever set this account's password
	// may not own it: drop the password before handing the account to the
	// address's verified owner.
	if user.EmailVerifiedAt == nil {
		values := db.Values{"password": nil, "email_verified_at": date.Now(ctx)}
		if err := model.Update(ctx, &user, values); err != nil {
			return nil, err
		}
	}
	if user.Provider == nil {
		values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
		if err := model.Update(ctx, &user, values); err != nil {
			return nil, err
		}
	}

	return &user, nil
}
