// Package suspensions locks accounts out, and lets them back in. A suspended
// account is signed out of the web on its next request, and its API tokens
// stop working, but its data stays.
package suspensions

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/handlers/adminusers"
	"app/i18n"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return adminusers.Change(r, models.Suspended, i18n.T(r).AdminSuspended, db.Values{"suspended_at": date.Now(r)})
}

func Destroy(r *web.Request) *web.Response {
	return adminusers.Change(r, models.Unsuspended, i18n.T(r).AdminUnsuspended, db.Values{"suspended_at": nil})
}
