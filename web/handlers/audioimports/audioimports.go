// Package audioimports turns a recording, such as a podcast episode, into a
// lesson by transcribing it.
package audioimports

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/jobs"
	"app/models"
	"app/support/languages"
)

// MaxUploadMB is the largest recording accepted; most speech-to-text APIs
// refuse larger files anyway...
const MaxUploadMB = 100

type NewRecording struct {
	Title    string      `json:"title"`
	Language string      `json:"language"`
	Audio    *web.Upload `json:"audio"`
}

func (f *NewRecording) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Title, rule.Required.Message(t.TitleRequired), rule.Max(255).Message(t.TitleTooLong)),
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
		rule.Field(&f.Audio,
			rule.Required.Message(t.AudioRequired),
			rule.Mimes("audio/*", "video/mp4", "video/webm").Message(t.AudioInvalid),
			rule.Max(MaxUploadMB*1024).Message(t.AudioInvalid),
		),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewRecording]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Audio.Store(r, storage.From(r), "audio")
	if err != nil {
		return web.Fail(err)
	}

	lesson := models.Lesson{
		UserID:    models.CurrentUser(r).ID,
		Language:  form.Language,
		Title:     strings.TrimSpace(form.Title),
		Kind:      models.AudioLesson,
		Status:    models.LessonProcessing,
		AudioPath: &path,
	}
	if err := model.Create(r, &lesson); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.TranscribeAudio{Lesson: lesson}); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.Created(lesson)
	}

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}
