// Package guidedanswers checks the answers of a guided lesson, on the server.
package guidedanswers

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/guided"
	"app/handlers/guidedattempts"
	"app/i18n"
)

// Given is an answer: the text typed, chosen, built from tiles or said, or
// for a match exercise the pairs made and the wrong taps on the way.
// skipped passes a listening or speaking exercise without a mistake.
type Given struct {
	ExerciseID int64       `json:"exercise_id"`
	Answer     string      `json:"answer"`
	Pairs      [][2]string `json:"pairs"`
	Mistakes   int         `json:"mistakes"`
	Skipped    bool        `json:"skipped"`
}

func (f *Given) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ExerciseID, rule.Required),
		rule.Field(&f.Answer, rule.Max(2000)),
		rule.Field(&f.Pairs, rule.Max(guided.MaxPairs)),
		rule.Field(&f.Mistakes, rule.Min(0), rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	attempt, err := guidedattempts.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Given]()
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.AnswerExercise(r, attempt, form.ExerciseID, guided.Answer{
		Text:     form.Answer,
		Pairs:    form.Pairs,
		Mistakes: form.Mistakes,
		Skipped:  form.Skipped,
	})
	switch {
	case errors.Is(err, actions.ErrAttemptFinished):
		return web.Abortf(http.StatusConflict, "%s", i18n.T(r).GuidedAttemptFinished)
	case errors.Is(err, actions.ErrNotInAttempt):
		return web.Invalid("exercise_id", i18n.T(r).GuidedNotInLesson)
	case err != nil:
		return web.Fail(err)
	}

	return web.JSON(result)
}
