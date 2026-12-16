package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/languages"
)

// Library is what the user can read in the language they're studying: the
// lessons on their own, and the books and other courses.
type Library struct {
	Lessons []models.Lesson `json:"lessons"`
	Courses []models.Course `json:"courses"`
}

// LibraryOf leaves out failed imports: there is nothing in them to read, and
// the reader already told the user why when the import failed.
func LibraryOf(ctx context.Context, user *models.User) (Library, error) {
	lessons, err := model.Query[models.Lesson]().
		WhereEq("user_id", user.ID).
		WhereEq("language", user.Language()).
		WhereNull("course_id").
		WhereNe("status", models.LessonFailed).
		OrderByRaw("coalesce(opened_at, created_at) desc, id desc").
		Limit(200).
		Get(ctx)
	if err != nil {
		return Library{}, err
	}

	courses, err := model.Query[models.Course]().
		WhereEq("user_id", user.ID).
		WhereEq("language", user.Language()).
		WithCount("lessons").
		Latest("updated_at").
		Get(ctx)

	return Library{Lessons: lessons, Courses: courses}, err
}

// RecentLessons are the lessons the user opened last, for picking up where
// they left off.
func RecentLessons(ctx context.Context, user *models.User, limit int) ([]models.Lesson, error) {
	return model.Query[models.Lesson]().
		Scope(models.OwnedBy[models.Lesson](user)).
		WhereEq("language", user.Language()).
		WhereNotNull("opened_at").
		WhereNe("status", models.LessonFailed).
		Latest("opened_at").
		Limit(limit).
		Get(ctx)
}

// CourseLessons are a course's chapters in order.
func CourseLessons(ctx context.Context, course *models.Course) ([]models.Lesson, error) {
	return model.Query[models.Lesson]().
		WhereEq("course_id", course.ID).
		WithCount("sentences").
		OrderBy("position").
		Get(ctx)
}

// Vocabulary is the user's words in the language they're studying, filtered
// by status and by a search in the word or its meaning, newest first.
func Vocabulary(user *models.User, status, search string) *model.Builder[models.Term] {
	query := model.Query[models.Term]().
		Scope(models.OwnedBy[models.Term](user)).
		WhereEq("language", user.Language()).
		With("lemma")
	if status == string(models.Learning) || status == string(models.Known) || status == string(models.Ignored) {
		query = query.WhereEq("status", status)
	}
	if search := strings.ToLower(strings.TrimSpace(search)); search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.Term]) *model.Builder[models.Term] {
			return q.WhereLike("text", "%"+search+"%", false).OrWhereLike("meaning", "%"+search+"%", false)
		})
	}

	return query.OrderByDesc("updated_at").OrderByDesc("id")
}

// Reader is everything the reader needs to show a lesson.
type Reader struct {
	Lesson    models.Lesson      `json:"lesson"`
	Sentences []models.Sentence  `json:"sentences"`
	Terms     []TermView         `json:"terms"`
	Language  languages.Language `json:"language"`
	HasAudio  bool               `json:"has_audio"`
	Previous  *Neighbour         `json:"previous"`
	Next      *Neighbour         `json:"next"`
}

// Neighbour is the chapter before or after a lesson in its course.
type Neighbour struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// OpenLesson loads a lesson for reading, with the user's words that appear in
// it, and remembers it as the one they opened last.
func OpenLesson(ctx context.Context, user *models.User, lesson *models.Lesson) (Reader, error) {
	sentences, err := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return Reader{}, err
	}

	var text strings.Builder
	for _, s := range sentences {
		text.WriteString(s.Text)
		text.WriteString("\n")
	}
	terms, err := TermsIn(ctx, user, lesson.Language, text.String())
	if err != nil {
		return Reader{}, err
	}

	if lesson.Status == models.LessonReady {
		if err := model.Update(ctx, lesson, db.Values{"opened_at": date.Now(ctx)}); err != nil {
			return Reader{}, err
		}
	}

	previous, next, err := neighbours(ctx, lesson)
	if err != nil {
		return Reader{}, err
	}

	language, _ := languages.Find(lesson.Language)

	return Reader{
		Lesson:    *lesson,
		Sentences: sentences,
		Terms:     terms,
		Language:  language,
		HasAudio:  lesson.HasAudio(),
		Previous:  previous,
		Next:      next,
	}, nil
}

func neighbours(ctx context.Context, lesson *models.Lesson) (*Neighbour, *Neighbour, error) {
	if lesson.CourseID == nil {
		return nil, nil, nil
	}

	pick := func(op string, desc bool) (*Neighbour, error) {
		q := model.Query[models.Lesson]().WhereEq("course_id", *lesson.CourseID).Where("position", op, lesson.Position)
		if desc {
			q = q.OrderByDesc("position")
		} else {
			q = q.OrderBy("position")
		}

		found, err := q.First(ctx)
		if db.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return &Neighbour{ID: found.ID, Title: found.Title}, nil
	}

	previous, err := pick("<", true)
	if err != nil {
		return nil, nil, err
	}
	next, err := pick(">", false)

	return previous, next, err
}
