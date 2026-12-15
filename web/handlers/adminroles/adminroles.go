// Package adminroles makes accounts administrators, and back.
package adminroles

import (
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/handlers/adminusers"
	"app/i18n"
	"app/models"
)

// Store makes the account an administrator.
func Store(r *web.Request) *web.Response {
	return adminusers.Change(r, models.Promoted, i18n.T(r).AdminPromoted, db.Values{"is_admin": true})
}

// Destroy takes the administrator role away. Nobody can demote themselves,
// so a server always keeps the administrator who is using it.
func Destroy(r *web.Request) *web.Response {
	return adminusers.Change(r, models.Demoted, i18n.T(r).AdminDemoted, db.Values{"is_admin": false})
}
