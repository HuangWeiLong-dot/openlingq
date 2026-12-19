// Package guidedreadings opens a unit's graded reading in the reader, as a
// lesson of the user's library.
package guidedreadings

import (
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	unit, err := model.FromRoute[models.GuidedUnit](r, "unit")
	if err != nil {
		return web.Fail(err)
	}

	lesson, err := actions.OpenReading(r, models.CurrentUser(r), unit, string(i18n.FromRequest(r)))
	if errors.Is(err, actions.ErrReadingLocked) {
		return web.Abortf(http.StatusForbidden, "%s", i18n.T(r).GuidedReadingLocked)
	}
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.Created(lesson)
	}

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}
