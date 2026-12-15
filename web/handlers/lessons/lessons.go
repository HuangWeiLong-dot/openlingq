// Package lessons is the user's library: listing, reading, renaming and
// deleting lessons, and creating one from pasted text.
package lessons

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
	"app/reading"
	"app/support/languages"
)

type NewLesson struct {
	Title    string `json:"title"`
	Language string `json:"language"`
	Text     string `json:"text"`
}

func (f *NewLesson) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Title, rule.Required.Message(t.TitleRequired), rule.Max(255).Message(t.TitleTooLong)),
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
		rule.Field(&f.Text, rule.Required.Message(t.TextRequired), rule.Max(200_000).Message(t.TextTooLong)),
	), nil
}

type RenameLesson struct {
	Title string `json:"title"`
}

func (f *RenameLesson) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Title, rule.Required.Message(t.TitleRequired), rule.Max(255).Message(t.TitleTooLong)),
	), nil
}

// Index lists the lessons and books in the language the user is studying.
func Index(r *web.Request) *web.Response {
	library, err := actions.LibraryOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Lessons/Index", inertia.Props{"lessons": library.Lessons, "courses": library.Courses})
}

// Create shows the ways to add something to read.
func Create(r *web.Request) *web.Response {
	return inertia.Render("Lessons/Create", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLesson]()
	if err != nil {
		return web.Fail(err)
	}

	lesson := models.Lesson{
		UserID:   models.CurrentUser(r).ID,
		Language: form.Language,
		Title:    strings.TrimSpace(form.Title),
		Kind:     models.TextLesson,
	}
	if err := actions.CreateLesson(r, &lesson, reading.Paragraphs(form.Text)); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.Created(lesson)
	}

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}

// Show opens a lesson in the reader, with the user's words that appear in it.
func Show(r *web.Request) *web.Response {
	lesson, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	reader, err := actions.OpenLesson(r, models.CurrentUser(r), &lesson)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Lessons/Show", inertia.Props{
		"lesson":    reader.Lesson,
		"sentences": reader.Sentences,
		"terms":     reader.Terms,
		"language":  reader.Language,
		"hasAudio":  reader.HasAudio,
		"previous":  reader.Previous,
		"next":      reader.Next,
	})
}

func Update(r *web.Request) *web.Response {
	lesson, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RenameLesson]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &lesson, db.Values{"title": strings.TrimSpace(form.Title)}); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		return web.JSON(lesson)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	lesson, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &lesson); err != nil {
		return web.Fail(err)
	}
	if lesson.AudioPath != nil {
		_ = storage.Delete(r, *lesson.AudioPath)
	}
	if r.WantsJSON() {
		return web.NoContent()
	}

	if lesson.CourseID != nil {
		return web.RedirectRoute("courses.show", "course", *lesson.CourseID)
	}

	return web.RedirectRoute("lessons.index")
}

// find returns the lesson in the route, or a 404 when it belongs to someone
// else, so other people's lessons can't be discovered.
func find(r *web.Request) (models.Lesson, error) {
	return model.Query[models.Lesson]().
		Scope(models.OwnedBy[models.Lesson](models.CurrentUser(r))).
		With("course").
		FromRoute(r, "lesson")
}
