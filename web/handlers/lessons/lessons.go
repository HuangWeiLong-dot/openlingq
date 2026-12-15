// Package lessons is the user's library: listing, reading, renaming and
// deleting lessons, and creating one from pasted text.
package lessons

import (
	"strings"

	"go.laravel.com/date"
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
	user := models.CurrentUser(r)

	lessons, err := model.Query[models.Lesson]().
		WhereEq("user_id", user.ID).
		WhereEq("language", user.Language()).
		WhereNull("course_id").
		OrderByRaw("coalesce(opened_at, created_at) desc, id desc").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	courses, err := model.Query[models.Course]().
		WhereEq("user_id", user.ID).
		WhereEq("language", user.Language()).
		WithCount("lessons").
		Latest("updated_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Lessons/Index", inertia.Props{"lessons": lessons, "courses": courses})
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

	return web.RedirectRoute("lessons.show", "lesson", &lesson)
}

// Show opens a lesson in the reader, with the user's words that appear in it.
func Show(r *web.Request) *web.Response {
	lesson, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	sentences, err := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var text strings.Builder
	for _, s := range sentences {
		text.WriteString(s.Text)
		text.WriteString("\n")
	}
	terms, err := actions.TermsIn(r, models.CurrentUser(r), lesson.Language, text.String())
	if err != nil {
		return web.Fail(err)
	}

	if lesson.Status == models.LessonReady {
		if err := model.Update(r, &lesson, db.Values{"opened_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	language, _ := languages.Find(lesson.Language)
	previous, next, err := neighbours(r, &lesson)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Lessons/Show", inertia.Props{
		"lesson":    lesson,
		"sentences": sentences,
		"terms":     terms,
		"language":  language,
		"hasAudio":  lesson.HasAudio(),
		"previous":  previous,
		"next":      next,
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

type neighbour struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// neighbours returns the chapters before and after a lesson in its course.
func neighbours(r *web.Request, lesson *models.Lesson) (*neighbour, *neighbour, error) {
	if lesson.CourseID == nil {
		return nil, nil, nil
	}

	pick := func(op string, desc bool) (*neighbour, error) {
		q := model.Query[models.Lesson]().WhereEq("course_id", *lesson.CourseID).Where("position", op, lesson.Position)
		if desc {
			q = q.OrderByDesc("position")
		} else {
			q = q.OrderBy("position")
		}

		found, err := q.First(r)
		if db.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return &neighbour{ID: found.ID, Title: found.Title}, nil
	}

	previous, err := pick("<", true)
	if err != nil {
		return nil, nil, err
	}
	next, err := pick(">", false)

	return previous, next, err
}
