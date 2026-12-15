// Package videoimports turns a YouTube video and its subtitles into a lesson.
package videoimports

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

type NewVideo struct {
	URL      string `json:"url"`
	Language string `json:"language"`
}

func (f *NewVideo) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.URL,
			rule.Required.Message(t.YouTubeInvalid),
			rule.Func(func(_ context.Context, field validation.Field) error {
				if _, ok := importers.YouTubeID(field.String()); !ok {
					return field.Fail(t.YouTubeInvalid)
				}
				return nil
			}),
		),
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewVideo]()
	if err != nil {
		return web.Fail(err)
	}

	id, _ := importers.YouTubeID(form.URL)
	source := "https://www.youtube.com/watch?v=" + id
	lesson := models.Lesson{
		UserID:    models.CurrentUser(r).ID,
		Language:  form.Language,
		Title:     "YouTube " + id,
		Kind:      models.YouTubeLesson,
		Status:    models.LessonProcessing,
		SourceURL: &source,
		YouTubeID: &id,
	}
	if err := model.Create(r, &lesson); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ImportYouTube{Lesson: lesson}); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.Created(lesson)
	}

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}
