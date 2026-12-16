package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

// appToken signs in through the API as the iOS and Android apps do.
func appToken(t *testing.T, client *laraveltest.Client, user models.User) string {
	t.Helper()

	type session struct {
		Token string `json:"token"`
	}

	return client.PostJSON("/api/v1/sessions", map[string]any{"email": user.Email, "password": "password", "device_name": "iPhone"}).
		AssertCreated().
		JSON[session]().Token
}

func TestTheAppsCheckTheServerBeforeSigningIn(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/instance").
		AssertOK().
		AssertJSONPath("name", "OpenLingQ").
		AssertJSONPath("registration", true).
		AssertJSONPath("providers.google", true).
		AssertJSONPath("languages.0.code", "ar").
		AssertJSONPath("desertant.enabled", true)
}

func TestTheAppsSignInWithAnEmailAndPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	token := appToken(t, client, user)

	client.AssertDatabaseHas("api_tokens", db.Values{"user_id": user.ID, "name": "iPhone"})
	client.WithToken(token).GetJSON("/api/v1/profile").
		AssertOK().
		AssertJSONPath("user.email", user.Email).
		AssertJSONPath("user.study_language", "es").
		AssertJSONMissingPath("user.password")
}

func TestTheAppsCannotSignInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/sessions", map[string]any{"email": user.Email, "password": "wrong"}).
		AssertUnprocessable().
		AssertInvalid("email")
	client.AssertDatabaseCount("api_tokens", 0)
}

func TestTheAppsNeedATokenAndSigningOutRevokesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	token := appToken(t, client, user)

	client.GetJSON("/api/v1/profile").AssertUnauthorized()

	client.WithToken(token).DeleteJSON("/api/v1/sessions/current", nil).AssertNoContent()
	client.WithToken(token).GetJSON("/api/v1/profile").AssertUnauthorized()
}

func TestTheAppsChooseTheStudyLanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	api := client.WithToken(appToken(t, client, user))

	api.GetJSON("/api/v1/dashboard").AssertOK().AssertJSONPath("stats", nil)

	api.PutJSON("/api/v1/profile/study-language", map[string]any{"language": "fr"}).
		AssertOK().
		AssertJSONPath("study_language", "fr")
	api.PutJSON("/api/v1/profile/study-language", map[string]any{"language": "xx"}).AssertInvalid("language")

	api.GetJSON("/api/v1/dashboard").AssertOK().AssertJSONPath("stats.known", 0)
}

func TestTheAppsListTheLibraryAndOpenALesson(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user))
	client.Create(factories.Lesson)
	model.InsertMany(client.Context(), []models.Sentence{{LessonID: lesson.ID, Position: 0, Text: "El zorro corre."}})
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("zorro"), factories.Status(models.Known)))
	api := client.WithToken(appToken(t, client, user))

	api.GetJSON("/api/v1/lessons").
		AssertOK().
		AssertJSONCount("lessons", 1).
		AssertJSONPath("lessons.0.id", lesson.ID)

	api.GetJSON(fmt.Sprintf("/api/v1/lessons/%d", lesson.ID)).
		AssertOK().
		AssertJSONPath("lesson.title", lesson.Title).
		AssertJSONPath("sentences.0.text", "El zorro corre.").
		AssertJSONPath("terms.0.status", "known").
		AssertJSONPath("language.code", "es").
		AssertJSONPath("has_audio", false)
}

func TestTheAppsCannotOpenOtherPeoplesLessons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	other := client.Create(factories.Lesson)
	api := client.WithToken(appToken(t, client, user))

	api.GetJSON(fmt.Sprintf("/api/v1/lessons/%d", other.ID)).AssertNotFound()
	api.DeleteJSON(fmt.Sprintf("/api/v1/lessons/%d", other.ID), nil).AssertNotFound()
	client.AssertModelExists(&other)
}

func TestTheAppsCreateRenameAndDeleteLessons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))

	type created struct {
		ID int64 `json:"id"`
	}
	lesson := api.PostJSON("/api/v1/lessons", map[string]any{"title": "Hola", "language": "es", "text": "Hola amigo. ¿Qué tal?"}).
		AssertCreated().
		AssertJSONPath("title", "Hola").
		JSON[created]()
	client.AssertDatabaseCount("sentences", 2)

	path := fmt.Sprintf("/api/v1/lessons/%d", lesson.ID)
	api.PatchJSON(path, map[string]any{"title": "Nuevo"}).AssertOK().AssertJSONPath("title", "Nuevo")
	api.DeleteJSON(path, nil).AssertNoContent()
	client.AssertDatabaseMissing("lessons", db.Values{"id": lesson.ID})
}

func TestTheAppsImportAnArticleInTheBackground(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))

	api.PostJSON("/api/v1/imports/articles", map[string]any{"url": "https://example.com/noticia", "language": "es"}).
		AssertCreated().
		AssertJSONPath("status", "processing").
		AssertJSONPath("kind", "article")
	queued.AssertPushed(func(job queuetest.Job[jobs.ImportArticle]) bool { return job.Job.Lesson.Kind == models.ArticleLesson })
}

func TestTheAppsSaveWordsAndReviewThem(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	api := client.WithToken(appToken(t, client, user))

	type saved struct {
		ID int64 `json:"id"`
	}
	term := api.PostJSON("/api/v1/terms", map[string]any{"language": "es", "text": "Zorro", "status": "learning", "meaning": "fox"}).
		AssertOK().
		AssertJSONPath("text", "zorro").
		JSON[saved]()

	api.GetJSON("/api/v1/terms?status=learning").AssertOK().AssertJSONPath("data.0.meaning", "fox").AssertJSONPath("total", 1)
	api.GetJSON("/api/v1/reviews").AssertOK().AssertJSONPath("cards.0.id", term.ID)

	api.PostJSON("/api/v1/reviews", map[string]any{"term_id": term.ID, "rating": 3}).AssertOK().AssertJSONPath("srs_reps", 1)
	api.GetJSON("/api/v1/reviews").AssertOK().AssertJSONCount("cards", 0)

	api.DeleteJSON(fmt.Sprintf("/api/v1/terms/%d", term.ID), nil).AssertNoContent()
	client.AssertDatabaseCount("terms", 0)
}

func TestTheAppsFinishAndReopenALesson(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user))
	api := client.WithToken(appToken(t, client, user))
	path := fmt.Sprintf("/api/v1/lessons/%d/completion", lesson.ID)

	api.PostJSON(path, map[string]any{"words": []string{"zorro"}}).AssertOK().AssertJSONPath("known", 1)
	api.DeleteJSON(path, nil).AssertNoContent()
	client.AssertDatabaseHas("lessons", db.Values{"id": lesson.ID, "completed_at": nil})
}

func TestTheAppsShowACourse(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	course := client.Create(factories.Course.For("user", user))
	client.Create(factories.Lesson.For("user", user).State(func(_ *factory.Faker, l *models.Lesson) { l.CourseID = &course.ID }))
	api := client.WithToken(appToken(t, client, user))

	api.GetJSON(fmt.Sprintf("/api/v1/courses/%d", course.ID)).
		AssertOK().
		AssertJSONPath("course.title", course.Title).
		AssertJSONCount("lessons", 1)
	api.DeleteJSON(fmt.Sprintf("/api/v1/courses/%d", course.ID), nil).AssertNoContent()
}
