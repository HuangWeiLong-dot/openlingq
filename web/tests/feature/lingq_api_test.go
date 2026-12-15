package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/apitokens"
	"app/jobs"
	"app/models"
	"app/tests"
)

// lingqClient sends requests as LingQ scripts do: Authorization: Token.
func lingqClient(t *testing.T) (*laraveltest.Client, models.User) {
	t.Helper()

	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	token, err := apitokens.Issue(client.Context(), &user, "lingq-youtube-batch")
	if err != nil {
		t.Fatal(err)
	}

	return client.WithHeader("Authorization", "Token "+token), user
}

const spanishVTT = `WEBVTT

00:00:01.000 --> 00:00:02.500
Hola a todos.

00:00:02.500 --> 00:00:04.000
Hoy hablamos de cocina.
`

// The request lingq-youtube-batch makes for each video: the subtitles it
// downloaded, the video's link, and a course by name.
func TestLingQScriptsImportAVideoWithItsSubtitles(t *testing.T) {
	client, user := lingqClient(t)

	res := client.Upload("/api/v3/es/lessons/import/", url.Values{
		"url":              {"https://www.youtube.com/watch?v=dQw4w9WgXcQ"},
		"title":            {"Cocina fácil"},
		"source":           {"Chrome"},
		"save":             {"true"},
		"tags":             {"cocina,youtube"},
		"collection_title": {"Recetas"},
	}, webtest.File{Field: "file", Name: "subs.vtt", Content: []byte(spanishVTT)}).
		AssertCreated()

	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Kind != models.YouTubeLesson || *lesson.YouTubeID != "dQw4w9WgXcQ" || lesson.Title != "Cocina fácil" || lesson.Language != "es" {
		t.Errorf("lesson = %+v", lesson)
	}
	if strings.Join(sentences, "|") != "Hola a todos.|Hoy hablamos de cocina." {
		t.Errorf("sentences = %q", sentences)
	}
	res.AssertJSONPath("id", float64(lesson.ID)).
		AssertJSONPath("lessonURL", fmt.Sprintf("http://example.com/lessons/%d", lesson.ID)).
		AssertJSONPath("collectionTitle", "Recetas")
	client.AssertDatabaseHas("courses", db.Values{"id": *lesson.CourseID, "user_id": user.ID, "title": "Recetas", "language": "es"})

	// The next video goes in the same course, after the first.
	client.Upload("/api/v3/es/lessons/import/", url.Values{
		"url": {"https://youtu.be/9bZkp7q19f0"}, "title": {"Segunda"}, "collection_title": {"Recetas"},
	}, webtest.File{Field: "file", Name: "subs.srt", Content: []byte("1\n00:00:01,000 --> 00:00:02,000\nOtra vez.\n")}).
		AssertCreated()

	client.AssertDatabaseCount("courses", 1)
	client.AssertDatabaseHas("lessons", db.Values{"title": "Segunda", "course_id": *lesson.CourseID, "position": 2})
}

func TestLingQScriptsImportTTMLSubtitles(t *testing.T) {
	client, user := lingqClient(t)

	client.Upload("/api/v3/es/lessons/import", url.Values{"url": {"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}, "title": {"TTML"}},
		webtest.File{Field: "file", Name: "subs.ttml", Content: []byte(`<tt xmlns="http://www.w3.org/ns/ttml"><body><div>
			<p begin="00:00:00.500" end="00:00:02.000">Buenos días.</p>
		</div></body></tt>`)}).
		AssertCreated()

	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Kind != models.YouTubeLesson || strings.Join(sentences, "|") != "Buenos días." {
		t.Errorf("lesson = %+v, sentences = %q", lesson, sentences)
	}
}

func TestLingQScriptsImportATextFile(t *testing.T) {
	client, user := lingqClient(t)

	client.Upload("/api/v3/es/lessons/import/", url.Values{"url": {"https://www.youtube.com/watch?v=txt-1"}, "title": {"Cuento"}},
		webtest.File{Field: "file", Name: "Cuento.txt", Content: []byte("Érase una vez un zorro.\n\nTenía hambre.")}).
		AssertCreated()

	lesson, sentences := onlyLesson(t, client, user)
	if lesson.Kind != models.TextLesson || lesson.YouTubeID != nil || strings.Join(sentences, "|") != "Érase una vez un zorro.|Tenía hambre." {
		t.Errorf("lesson = %+v, sentences = %q", lesson, sentences)
	}
}

func TestLingQScriptsCreateTextLessonsInACourse(t *testing.T) {
	client, user := lingqClient(t)
	course := models.Course{UserID: user.ID, Language: "es", Title: "Cuentos"}
	if err := model.Create(client.Context(), &course); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/v3/es/lessons/", map[string]any{
		"title": "El zorro", "text": "<p>El zorro tenía hambre.</p><p>Vio unas uvas.</p>",
		"collection": course.ID, "status": "private", "level": 3, "tags": []string{"fábula"},
	}).AssertCreated().AssertJSONPath("collectionId", float64(course.ID))

	lesson, sentences := onlyLesson(t, client, user)
	if *lesson.CourseID != course.ID || lesson.Position != 1 || strings.Join(sentences, "|") != "El zorro tenía hambre.|Vio unas uvas." {
		t.Errorf("lesson = %+v, sentences = %q", lesson, sentences)
	}
}

func TestLingQScriptsCannotUseSomeoneElsesCourse(t *testing.T) {
	client, _ := lingqClient(t)
	stranger := client.Create(factories.User)
	course := models.Course{UserID: stranger.ID, Language: "es", Title: "Ajeno"}
	if err := model.Create(client.Context(), &course); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/v3/es/lessons/", map[string]any{"title": "x", "text": "Hola.", "collection": course.ID}).
		AssertStatus(400)
	client.AssertDatabaseCount("lessons", 0)
}

func TestLingQScriptsLinkingAVideoQueuesItsSubtitles(t *testing.T) {
	client, user := lingqClient(t)
	queued := queuetest.New(client)

	client.Post("/api/v3/es/lessons/import/", url.Values{"url": {"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}}).
		AssertCreated().
		AssertJSONPath("status", "processing")

	lesson, _ := onlyLesson(t, client, user)
	queued.AssertPushed(func(job queuetest.Job[jobs.ImportYouTube]) bool { return job.Job.Lesson.ID == lesson.ID })
}

func TestLingQScriptsGetA400ForFilesWithoutSubtitles(t *testing.T) {
	client, _ := lingqClient(t)

	client.Upload("/api/v3/es/lessons/import/", url.Values{"url": {"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}, "title": {"x"}},
		webtest.File{Field: "file", Name: "subs.vtt", Content: []byte("WEBVTT\n")}).
		AssertStatus(400).
		AssertJSONPath("detail", "The file has no subtitles.")
	client.Post("/api/v3/xx/lessons/import/", url.Values{"title": {"x"}, "text": {"Hola."}}).AssertStatus(400)
	client.Post("/api/v3/es/lessons/import/", url.Values{"title": {"x"}}).AssertStatus(400)
	client.AssertDatabaseCount("lessons", 0)
}

func TestLingQScriptsNeedAToken(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Authorization", "Token olq_wrong").
		Post("/api/v3/es/lessons/import/", url.Values{"title": {"x"}, "text": {"Hola."}}).
		AssertUnauthorized()
}

func TestLingQScriptsListAndCreateCourses(t *testing.T) {
	client, _ := lingqClient(t)

	client.PostJSON("/api/v3/es/collections/", map[string]any{"title": "Podcasts", "description": "Mis podcasts"}).
		AssertCreated().
		AssertJSONPath("title", "Podcasts")
	client.Upload("/api/v3/es/lessons/import/", url.Values{"title": {"Uno"}, "collection_title": {"Podcasts"}},
		webtest.File{Field: "file", Name: "uno.txt", Content: []byte("Hola.")}).
		AssertCreated()

	client.GetJSON("/api/v3/es/collections/my/").
		AssertOK().
		AssertJSONPath("count", float64(1)).
		AssertJSONPath("results.0.title", "Podcasts").
		AssertJSONPath("results.0.lessonsCount", float64(1))
	client.GetJSON("/api/v3/fr/collections/my/").AssertJSONPath("count", float64(0))
}
