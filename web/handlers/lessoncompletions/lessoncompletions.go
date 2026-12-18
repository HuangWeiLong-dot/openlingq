// Package lessoncompletions finishes a lesson: the words the user read without
// looking up become known, as in LingQ.
package lessoncompletions

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Completion struct {
	// Words are the lesson's words that were still new.
	Words []string `json:"words"`
}

func (f *Completion) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Words, rule.Max(20_000), rule.Each(rule.Max(255))))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	lesson, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](user)).FromRoute(r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Completion]()
	if err != nil {
		return web.Fail(err)
	}

	known, err := actions.MarkKnown(r, user, lesson.Language, form.Words)
	if err != nil {
		return web.Fail(err)
	}
	firstTime := lesson.CompletedAt == nil
	if err := model.Update(r, &lesson, db.Values{"completed_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	if firstTime {
		if err := actions.AwardXP(r, user, actions.ReadingXP, 0); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]int{"known": known})
}

func Destroy(r *web.Request) *web.Response {
	lesson, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](models.CurrentUser(r))).FromRoute(r, "lesson")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &lesson, db.Values{"completed_at": nil}); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.NoContent()
	}

	return web.Back()
}
