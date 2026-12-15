// Package articleimports turns a web article into a lesson.
package articleimports

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/importers"
	"app/jobs"
	"app/models"
	"app/support/languages"
)

type NewArticle struct {
	URL      string `json:"url"`
	Language string `json:"language"`
}

func (f *NewArticle) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.URL,
			rule.Required.Message(t.URLInvalid),
			rule.Max(2000).Message(t.URLInvalid),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if _, err := importers.PublicURL(field.String()); err != nil {
					return field.Fail(t.URLInvalid)
				}
				return nil
			}),
		),
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
	), nil
}

// Store saves the lesson right away and fetches the article in the
// background; the reader shows it once it's ready.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewArticle]()
	if err != nil {
		return web.Fail(err)
	}

	page, _ := importers.PublicURL(form.URL)
	source := page.String()
	lesson := models.Lesson{
		UserID:    models.CurrentUser(r).ID,
		Language:  form.Language,
		Title:     page.Host,
		Kind:      models.ArticleLesson,
		Status:    models.LessonProcessing,
		SourceURL: &source,
	}
	if err := model.Create(r, &lesson); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ImportArticle{Lesson: lesson}); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.Created(lesson)
	}

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}
