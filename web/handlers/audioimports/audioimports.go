// Package audioimports turns a recording, such as a podcast episode, into a
// lesson by transcribing it.
package audioimports

import (
	"encoding/json"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/jobs"
	"app/models"
	"app/reading"
	"app/support/languages"
)

// MaxUploadMB is the largest recording accepted; most speech-to-text APIs
// refuse larger files anyway...
const MaxUploadMB = 100

type NewRecording struct {
	Title    string      `json:"title"`
	Language string      `json:"language"`
	Audio    *web.Upload `json:"audio"`
	// Transcript is the recording's words with their times, as JSON, when
	// the device transcribed it already (Voz in the browser or the apps).
	// The lesson is then ready at once, and the server transcribes nothing.
	Transcript string `json:"transcript"`
}

func (f *NewRecording) words() []reading.Word {
	var words []reading.Word
	if json.Unmarshal([]byte(f.Transcript), &words) != nil {
		return nil
	}

	return words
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
		rule.Field(&f.Transcript, rule.When(f.Transcript != "", rule.JSON.Message(t.TranscriptInvalid))),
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
	if cues := reading.CuesFromWords(form.words()); len(cues) > 0 {
		lesson.Status = models.LessonReady
		if err := actions.CreateTimedLesson(r, &lesson, reading.MergeCues(cues, 20000)); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Create(r, &lesson); err != nil {
			return web.Fail(err)
		}
		if _, err := queue.Dispatch(r, jobs.TranscribeAudio{Lesson: lesson}); err != nil {
			return web.Fail(err)
		}
	}

	if r.WantsJSON() {
		return web.Created(lesson)
	}

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}
