// Package guidedattempts plays guided lessons and unit tests: starting one
// and showing it in the player.
package guidedattempts

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

// NewAttempt starts a lesson, or with unit_id instead a unit's test.
type NewAttempt struct {
	LessonID *int64 `json:"lesson_id"`
	UnitID   *int64 `json:"unit_id"`
}

func (f *NewAttempt) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)
	if f.LessonID == nil && f.UnitID == nil {
		return validation.For(f, rule.Field(&f.LessonID, rule.Required.Message(t.GuidedLessonRequired))), nil
	}

	return validation.For(f), nil
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[NewAttempt]()
	if err != nil {
		return web.Fail(err)
	}

	var view actions.AttemptView
	if form.LessonID != nil {
		lesson, err := model.Find[models.GuidedLesson](r, *form.LessonID)
		if err != nil {
			return web.Fail(err)
		}
		view, err = actions.StartLesson(r, user, lesson, string(i18n.FromRequest(r)))
		if errors.Is(err, actions.ErrLessonLocked) {
			return web.Abortf(http.StatusForbidden, "%s", i18n.T(r).GuidedLessonLocked)
		}
		if err != nil {
			return web.Fail(err)
		}
	} else {
		unit, err := model.Find[models.GuidedUnit](r, *form.UnitID)
		if err != nil {
			return web.Fail(err)
		}
		if view, err = actions.StartTest(r, user, unit, string(i18n.FromRequest(r))); err != nil {
			return web.Fail(err)
		}
	}

	if r.WantsJSON() {
		return web.Created(view)
	}

	return web.RedirectRoute("guided.attempts.show", "attempt", view.ID)
}

// Show opens an attempt in the player, with the answers given so far and the
// exercises due again in the retry round, so a reload carries on where it was.
func Show(r *web.Request) *web.Response {
	attempt, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	view, err := actions.ShowAttempt(r, attempt, string(i18n.FromRequest(r)))
	if err != nil {
		return web.Fail(err)
	}
	answers, err := model.Query[models.GuidedAnswer]().WhereEq("guided_attempt_id", attempt.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	given, dueAgain := actions.GivenAnswers(attempt, answers), actions.DueAgain(attempt, answers)

	if r.WantsJSON() {
		return web.JSON(map[string]any{"attempt": view, "answers": given, "due_again": dueAgain, "finished": attempt.FinishedAt != nil})
	}

	return inertia.Render("Guided/Play", inertia.Props{"attempt": view, "answers": given, "due_again": dueAgain, "finished": attempt.FinishedAt != nil})
}

// Find returns the attempt in the route, or a 404 when it is someone else's.
func Find(r *web.Request) (models.GuidedAttempt, error) {
	return model.Query[models.GuidedAttempt]().
		Scope(models.OwnedBy[models.GuidedAttempt](models.CurrentUser(r))).
		FromRoute(r, "attempt")
}
