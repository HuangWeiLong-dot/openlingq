// Package onboardingdismissals puts the setup guide away for good.
package onboardingdismissals

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r), db.Values{"onboarding_dismissed_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
