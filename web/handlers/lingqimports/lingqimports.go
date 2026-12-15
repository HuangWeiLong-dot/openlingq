// Package lingqimports answers LingQ's lesson import API, so scripts written
// for LingQ, such as lingq-youtube-batch, can add lessons here by pointing
// them at this server with an OpenLingQ API token.
package lingqimports

import (
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/importers"
	"app/jobs"
	"app/models"
	"app/reading"
	"app/support/languages"
)

// MaxFileMB is the largest subtitle or text file accepted.
const MaxFileMB = 5

// NewLesson is what LingQ's POST /api/v3/{lang}/lessons/import/ and
// /api/v3/{lang}/lessons/ take, as multipart, a form or JSON. Fields LingQ
// uses for its catalogue (status, level, tags, image) don't apply here and are
// ignored.
type NewLesson struct {
	Title           string      `json:"title"`
	Text            string      `json:"text"`
	URL             string      `json:"url"`
	OriginalURL     string      `json:"original_url"`
	File            *web.Upload `json:"file"`
	Collection      *int64      `json:"collection"`
	CollectionTitle string      `json:"collection_title"`
}

// Lesson is the reply, with the fields LingQ clients read.
type Lesson struct {
	ID              int64               `json:"id"`
	Title           string              `json:"title"`
	URL             string              `json:"url"`
	LessonURL       string              `json:"lessonURL"`
	OriginalURL     *string             `json:"originalUrl"`
	Collection      *int64              `json:"collectionId"`
	CollectionTitle *string             `json:"collectionTitle"`
	Status          models.LessonStatus `json:"status"`
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	language, ok := languages.Find(r.PathValue("language"))
	if !ok {
		return invalid("This server doesn't teach %q.", r.PathValue("language"))
	}

	form, err := r.Bind[NewLesson]()
	if err != nil {
		return web.Fail(err)
	}

	lesson := models.Lesson{UserID: user.ID, Language: language.Code, Title: truncate(strings.TrimSpace(form.Title), 255)}
	if source := firstOf(form.URL, form.OriginalURL); source != "" {
		lesson.SourceURL = &source
		if id, ok := importers.YouTubeID(source); ok {
			lesson.YouTubeID = &id
			lesson.Kind = models.YouTubeLesson
		}
	}

	course, failure := courseFor(r, user, language.Code, form)
	if failure != nil {
		return failure
	}
	if course != nil {
		lesson.CourseID = &course.ID
		if lesson.Position, err = nextPosition(r, course); err != nil {
			return web.Fail(err)
		}
	}

	switch {
	case form.File != nil:
		if failure := fromFile(r, &lesson, form.File); failure != nil {
			return failure
		}
	case form.Text != "":
		if lesson.Title == "" {
			return invalid("Give the lesson a title.")
		}
		if lesson.Kind == "" {
			lesson.Kind = models.TextLesson
		}
		if err := actions.CreateLesson(r, &lesson, paragraphs(form.Text)); err != nil {
			return web.Fail(err)
		}
	case lesson.YouTubeID != nil:
		// Without subtitles sent along, the server fetches them itself, as
		// when a YouTube link is imported in the app.
		if lesson.Title == "" {
			lesson.Title = "YouTube " + *lesson.YouTubeID
		}
		lesson.Status = models.LessonProcessing
		if err := model.Create(r, &lesson); err != nil {
			return web.Fail(err)
		}
		if _, err := queue.Dispatch(r, jobs.ImportYouTube{Lesson: lesson}); err != nil {
			return web.Fail(err)
		}
	default:
		return invalid("Send the lesson's text, a subtitle or text file, or a YouTube url.")
	}

	reply := Lesson{
		ID:          lesson.ID,
		Title:       lesson.Title,
		URL:         urls.To(r, fmt.Sprintf("/lessons/%d", lesson.ID)),
		OriginalURL: lesson.SourceURL,
		Collection:  lesson.CourseID,
		Status:      lesson.Status,
	}
	reply.LessonURL = reply.URL
	if lesson.Status == "" {
		reply.Status = models.LessonReady
	}
	if course != nil {
		reply.CollectionTitle = &course.Title
	}

	return web.Created(reply)
}

// fromFile makes the lesson from an uploaded subtitle file, keeping its
// timings so a YouTube video plays along, or from a plain text file.
func fromFile(r *web.Request, lesson *models.Lesson, upload *web.Upload) *web.Response {
	if upload.Size > MaxFileMB<<20 {
		return invalid("The file is larger than %d MB.", MaxFileMB)
	}
	file, err := upload.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}
	if !utf8.Valid(data) {
		return invalid("The file isn't UTF-8 text.")
	}

	name := strings.TrimSuffix(upload.Name, path.Ext(upload.Name))
	if lesson.Title == "" {
		lesson.Title = truncate(strings.TrimSpace(name), 255)
	}
	if lesson.Title == "" {
		return invalid("Give the lesson a title.")
	}

	var cues []reading.Cue
	switch strings.ToLower(path.Ext(upload.Name)) {
	case ".vtt", ".srt":
		cues = reading.ParseVTT(string(data))
	case ".ttml", ".dfxp", ".xml":
		if cues, err = reading.ParseTTML(data); err != nil {
			return invalid("The subtitles couldn't be read: %v", err)
		}
	default:
		if lesson.Kind == "" || lesson.Kind == models.YouTubeLesson {
			lesson.Kind = models.TextLesson
		}
		text := paragraphs(string(data))
		if len(text) == 0 {
			return invalid("The file is empty.")
		}
		if err := actions.CreateLesson(r, lesson, text); err != nil {
			return web.Fail(err)
		}

		return nil
	}

	if len(cues) == 0 {
		return invalid("The file has no subtitles.")
	}
	if lesson.Kind == "" {
		lesson.Kind = models.TextLesson
	}
	if err := actions.CreateTimedLesson(r, lesson, reading.MergeCues(cues, 20000)); err != nil {
		return web.Fail(err)
	}

	return nil
}

// courseFor finds the course a lesson goes in: LingQ's collection id, or a
// collection title, which makes the course when the user has none by that
// name.
func courseFor(r *web.Request, user *models.User, language string, form NewLesson) (*models.Course, *web.Response) {
	query := model.Query[models.Course]().Scope(models.OwnedBy[models.Course](user)).WhereEq("language", language)

	if form.Collection != nil {
		course, err := query.WhereEq("id", *form.Collection).First(r)
		if db.IsNotFound(err) {
			return nil, invalid("There's no course %d in this language.", *form.Collection)
		}
		if err != nil {
			return nil, web.Fail(err)
		}

		return &course, nil
	}

	title := truncate(strings.TrimSpace(form.CollectionTitle), 255)
	if title == "" {
		return nil, nil
	}
	course, err := query.WhereEq("title", title).First(r)
	if db.IsNotFound(err) {
		course = models.Course{UserID: user.ID, Language: language, Title: title}
		err = model.Create(r, &course)
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	return &course, nil
}

func nextPosition(r *web.Request, course *models.Course) (int64, error) {
	count, err := model.Query[models.Lesson]().WhereEq("course_id", course.ID).Count(r)

	return int64(count) + 1, err
}

// paragraphs reads plain text, or the HTML paragraphs LingQ clients wrap
// their text in.
func paragraphs(text string) []string {
	if strings.Contains(text, "<p") || strings.Contains(text, "<br") {
		if doc, err := reading.ParseHTML(strings.NewReader(text)); err == nil && len(doc.Paragraphs) > 0 {
			return doc.Paragraphs
		}
	}

	return reading.Paragraphs(text)
}

// invalid answers as LingQ does, with a 400 and a detail, which LingQ clients
// show and move on from rather than retry.
func invalid(format string, args ...any) *web.Response {
	return web.JSON(map[string]string{"detail": fmt.Sprintf(format, args...)}).WithStatus(http.StatusBadRequest)
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}

	return ""
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}

	return s
}
