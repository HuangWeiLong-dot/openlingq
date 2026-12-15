// Package exports lets users take all their data with them: everything as
// JSON or CSV, and their words as an Anki deck.
package exports

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("Settings/Export", nil)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	stamp := date.Now(r).Format("2006-01-02")

	switch r.PathValue("format") {
	case "json":
		data, err := collect(r, user)
		if err != nil {
			return web.Fail(err)
		}
		body, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return web.Fail(err)
		}

		return web.Attachment("openlingq-"+stamp+".json", bytes.NewReader(body))
	case "csv":
		data, err := collect(r, user)
		if err != nil {
			return web.Fail(err)
		}
		archive, err := csvArchive(data)
		if err != nil {
			return web.Fail(err)
		}

		return web.Attachment("openlingq-"+stamp+".zip", bytes.NewReader(archive))
	case "anki":
		deck, err := ankiDeck(r, user)
		if err != nil {
			return web.Fail(err)
		}

		return web.Attachment("openlingq-"+user.Language()+"-anki-"+stamp+".txt", strings.NewReader(deck))
	}

	return web.Abort(http.StatusNotFound)
}

type lessonExport struct {
	models.Lesson
	Sentences []models.Sentence `json:"sentences"`
}

type export struct {
	ExportedAt time.Time       `json:"exported_at"`
	User       exportedUser    `json:"user"`
	Terms      []models.Term   `json:"terms"`
	Courses    []models.Course `json:"courses"`
	Lessons    []lessonExport  `json:"lessons"`
	Reviews    []models.Review `json:"reviews"`
}

type exportedUser struct {
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	StudyLanguage *string `json:"study_language"`
}

func collect(r *web.Request, user *models.User) (export, error) {
	data := export{
		ExportedAt: date.Now(r),
		User:       exportedUser{Name: user.Name, Email: user.Email, StudyLanguage: user.StudyLanguage},
	}
	var err error

	if data.Terms, err = model.Query[models.Term]().Scope(models.OwnedBy[models.Term](user)).With("lemma").OrderBy("id").Get(r); err != nil {
		return data, err
	}
	if data.Courses, err = model.Query[models.Course]().Scope(models.OwnedBy[models.Course](user)).OrderBy("id").Get(r); err != nil {
		return data, err
	}
	if data.Reviews, err = model.Query[models.Review]().Scope(models.OwnedBy[models.Review](user)).OrderBy("id").Get(r); err != nil {
		return data, err
	}

	lessons, err := model.Query[models.Lesson]().Scope(models.OwnedBy[models.Lesson](user)).OrderBy("id").Get(r)
	if err != nil {
		return data, err
	}
	sentences, err := model.Query[models.Sentence]().WhereIn("lesson_id", model.Keys(lessons)).OrderBy("lesson_id").OrderBy("position").Get(r)
	if err != nil {
		return data, err
	}
	byLesson := map[int64][]models.Sentence{}
	for _, s := range sentences {
		byLesson[s.LessonID] = append(byLesson[s.LessonID], s)
	}
	data.Lessons = make([]lessonExport, len(lessons))
	for i, lesson := range lessons {
		data.Lessons[i] = lessonExport{Lesson: lesson, Sentences: append([]models.Sentence{}, byLesson[lesson.ID]...)}
	}
	if data.Terms == nil {
		data.Terms = []models.Term{}
	}
	if data.Courses == nil {
		data.Courses = []models.Course{}
	}
	if data.Reviews == nil {
		data.Reviews = []models.Review{}
	}

	return data, nil
}

func csvArchive(data export) ([]byte, error) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)

	write := func(name string, header []string, rows [][]string) error {
		file, err := archive.Create(name)
		if err != nil {
			return err
		}
		w := csv.NewWriter(file)
		if err := w.Write(header); err != nil {
			return err
		}
		if err := w.WriteAll(rows); err != nil {
			return err
		}

		return w.Error()
	}

	var terms [][]string
	for _, t := range data.Terms {
		lemma := ""
		if t.Lemma != nil {
			lemma = t.Lemma.Text
		}
		terms = append(terms, []string{strconv.FormatInt(t.ID, 10), t.Language, t.Text, string(t.Status), deref(t.Meaning), lemma, deref(t.Context),
			strconv.FormatInt(t.SRSInterval, 10), timestamp(t.DueAt), timestamp(t.KnownAt), t.CreatedAt.Format(time.RFC3339)})
	}
	// reviews.csv's word_id is the id column here.
	if err := write("words.csv", []string{"id", "language", "word", "status", "meaning", "lemma", "context", "interval_days", "due_at", "known_at", "created_at"}, terms); err != nil {
		return nil, err
	}

	var lessons [][]string
	for _, l := range data.Lessons {
		var text []string
		for _, s := range l.Sentences {
			text = append(text, s.Text)
		}
		course := ""
		if l.CourseID != nil {
			course = strconv.FormatInt(*l.CourseID, 10)
		}
		lessons = append(lessons, []string{strconv.FormatInt(l.ID, 10), course, l.Language, l.Title, string(l.Kind),
			deref(l.SourceURL), timestamp(l.CompletedAt), strings.Join(text, " ")})
	}
	if err := write("lessons.csv", []string{"id", "course_id", "language", "title", "kind", "source_url", "completed_at", "text"}, lessons); err != nil {
		return nil, err
	}

	var reviews [][]string
	for _, rv := range data.Reviews {
		reviews = append(reviews, []string{strconv.FormatInt(rv.TermID, 10), strconv.FormatInt(rv.Rating, 10), rv.ReviewedAt.Format(time.RFC3339)})
	}
	if err := write("reviews.csv", []string{"word_id", "rating", "reviewed_at"}, reviews); err != nil {
		return nil, err
	}

	if err := archive.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// ankiDeck writes the words being learned in Anki's text import format, with
// headers that tell Anki the separator, note type and deck...
func ankiDeck(r *web.Request, user *models.User) (string, error) {
	terms, err := model.Query[models.Term]().
		Scope(models.OwnedBy[models.Term](user)).
		WhereEq("language", user.Language()).
		WhereEq("status", models.Learning).
		OrderBy("text").
		Get(r)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "#separator:tab\n#html:true\n#notetype:Basic\n#deck:openlingq::%s\n#tags column:3\n", user.Language())
	for _, t := range terms {
		back := html.EscapeString(deref(t.Meaning))
		if t.Context != nil {
			back += "<br><br><i>" + html.EscapeString(*t.Context) + "</i>"
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\n", field(html.EscapeString(t.Text)), field(back), "openlingq "+t.Language)
	}

	return b.String(), nil
}

func field(s string) string {
	return strings.NewReplacer("\t", " ", "\n", "<br>", "\r", "").Replace(s)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func timestamp(t *time.Time) string {
	if t == nil {
		return ""
	}

	return t.Format(time.RFC3339)
}
