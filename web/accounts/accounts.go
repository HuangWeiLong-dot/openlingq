// Package accounts keeps suspended people out and lets administrators in.
package accounts

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

// seenEvery is how stale last_seen_at may get before a request refreshes it,
// so browsing doesn't write to the users table on every page.
const seenEvery = 10 * time.Minute

// Active signs suspended people out, and notes when everyone else was last
// seen. It runs on every web request, after the session middleware.
type Active struct{}

func (Active) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	if user.SuspendedAt != nil {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "error", i18n.T(r).AccountSuspended)

		return web.RedirectRoute("login")
	}

	if err := Seen(r, user); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Seen records that user is using the app now, at most every few minutes.
func Seen(ctx context.Context, user *models.User) error {
	now := date.Now(ctx)
	if user.LastSeenAt != nil && now.Sub(*user.LastSeenAt) < seenEvery {
		return nil
	}
	user.LastSeenAt = &now
	_, err := db.Table("users").WhereEq("id", user.ID).Update(ctx, db.Values{"last_seen_at": now})

	return err
}

// Admins answers 404 to everyone but administrators, so the admin pages
// don't reveal that they exist.
type Admins struct{}

func (Admins) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
