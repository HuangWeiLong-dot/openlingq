// Package guidedcompletions finishes a guided lesson or unit test: XP, the
// streak, and the lesson's words in the user's vocabulary.
package guidedcompletions

import (
	"errors"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/guidedattempts"
	"app/i18n"
	"app/models"
)

// Finish carries the device's time zone (IANA, like Europe/Madrid), which
// decides when the learner's day starts for the streak, and, for a lesson
// finished offline and sent later, when it was finished (RFC 3339).
type Finish struct {
	TimeZone   string `json:"time_zone"`
	FinishedAt string `json:"finished_at"`
}

func (f *Finish) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TimeZone, rule.Max(64)), rule.Field(&f.FinishedAt, rule.Max(64)))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	attempt, err := guidedattempts.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Finish]()
	if err != nil {
		return web.Fail(err)
	}
	var finishedAt *time.Time
	if form.FinishedAt != "" {
		at, err := time.Parse(time.RFC3339, form.FinishedAt)
		if err != nil {
			return web.Invalid("finished_at", i18n.T(r).GuidedFinishedAt)
		}
		finishedAt = &at
	}
	if err := actions.SetTimeZone(r, user, form.TimeZone); err != nil {
		return web.Fail(err)
	}

	completion, err := actions.CompleteAttempt(r, user, attempt, finishedAt, string(i18n.FromRequest(r)))
	if errors.Is(err, actions.ErrAttemptUnfinished) {
		return web.Invalid("attempt", i18n.T(r).GuidedAnswerEverything)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(completion)
}
