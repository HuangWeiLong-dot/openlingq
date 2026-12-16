package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotSeeTheLibrary(t *testing.T) {
	client := tests.New(t)

	client.Get("/lessons").AssertRedirect("/login")
}

func TestUsersChooseALanguageBeforeTheLibrary(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/lessons").AssertRedirect("/dashboard")
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("stats", nil)
}

func TestUsersChooseTheLanguageTheyStudy(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/study-language", url.Values{"language": {"ja"}}).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "study_language": "ja"})

	client.ActingAs(&user).Put("/study-language", url.Values{"language": {"klingon"}}).AssertInvalid("language")
}

func TestTheLibraryListsOnlyTheUsersLessonsInTheirLanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) { l.Title = "Mi lección" })
	client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) { l.Title = "Ma leçon"; l.Language = "fr" })
	client.Create(factories.Lesson, func(l *models.Lesson) { l.Title = "Someone else's" })
	client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) { l.Title = "Failed import"; l.Status = models.LessonFailed })

	client.ActingAs(&user).Get("/lessons").
		AssertOK().
		AssertInertia("Lessons/Index").
		AssertProp("lessons.0.title", "Mi lección").
		AssertPropMissing("lessons.1")
}

func TestUsersCreateALessonFromText(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	res := client.ActingAs(&user).Post("/lessons", url.Values{
		"title":    {"El zorro"},
		"language": {"es"},
		"text":     {"El zorro es rápido. Salta el río.\n\nFin."},
	})

	lesson, err := model.Query[models.Lesson]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/lessons/%d", lesson.ID))

	sentences, err := model.Query[models.Sentence]().WhereEq("lesson_id", lesson.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range sentences {
		got = append(got, fmt.Sprintf("%d:%s", s.Paragraph, s.Text))
	}
	if want := "0:El zorro es rápido.|0:Salta el río.|1:Fin."; strings.Join(got, "|") != want {
		t.Errorf("sentences = %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestCreatingALessonValidatesTheForm(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Post("/lessons", url.Values{"language": {"xx"}}).AssertInvalid("title", "language", "text")
	client.AssertDatabaseCount("lessons", 0)
}

func TestTheReaderShowsTheLessonWithTheUsersWordsInIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user))
	model.InsertMany(client.Context(), []models.Sentence{{LessonID: lesson.ID, Position: 0, Text: "El Zorro corre."}})
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("zorro"), factories.Status(models.Known)))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("gato")))

	client.ActingAs(&user).Get(fmt.Sprintf("/lessons/%d", lesson.ID)).
		AssertOK().
		AssertInertia("Lessons/Show").
		AssertProp("sentences.0.text", "El Zorro corre.").
		AssertProp("terms.0.text", "zorro").
		AssertProp("terms.0.status", "known").
		AssertPropMissing("terms.1").
		AssertProp("language.code", "es")

	opened, _ := model.Find[models.Lesson](client.Context(), lesson.ID)
	if opened.OpenedAt == nil {
		t.Error("opening the lesson should record when it was opened")
	}
}

func TestUsersCannotOpenOtherPeoplesLessons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	other := client.Create(factories.Lesson)

	client.ActingAs(&user).Get(fmt.Sprintf("/lessons/%d", other.ID)).AssertNotFound()
	client.ActingAs(&user).Delete(fmt.Sprintf("/lessons/%d", other.ID)).AssertNotFound()
	client.AssertModelExists(&other)
}

func TestUsersRenameAndDeleteTheirLessons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user))

	client.ActingAs(&user).Patch(fmt.Sprintf("/lessons/%d", lesson.ID), url.Values{"title": {"Nuevo"}})
	client.AssertDatabaseHas("lessons", db.Values{"id": lesson.ID, "title": "Nuevo"})

	client.ActingAs(&user).Delete(fmt.Sprintf("/lessons/%d", lesson.ID)).AssertRedirect("/lessons")
	client.AssertModelMissing(&lesson)
}

func TestFinishingALessonMarksItsNewWordsKnown(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user))
	learning := client.Create(factories.Term.State(factories.Owner(user), factories.Text("río")))

	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/lessons/%d/completion", lesson.ID), map[string]any{"words": []string{"Zorro", "zorro", "río", "salta"}}).
		AssertOK().
		AssertJSON(map[string]any{"known": 2})

	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "text": "zorro", "status": "known"})
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "text": "salta", "status": "known"})
	client.AssertDatabaseHas("terms", db.Values{"id": learning.ID, "status": "learning"})

	finished, _ := model.Find[models.Lesson](client.Context(), lesson.ID)
	if finished.CompletedAt == nil {
		t.Error("the lesson should be completed")
	}
}

func TestTheDashboardAsksNewUsersWhichLanguageTheyreLearning(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertInertia("Dashboard").AssertProp("stats", nil)
	client.ActingAs(&user).Get("/lessons").AssertRedirect("/dashboard")
}

func TestTheDashboardShowsProgressAndRecentLessons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lesson := client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) { l.OpenedAt = new(client.Now()) })
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("casa"), factories.Status(models.Known)))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("perro")))

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("stats.known", 1).
		AssertProp("stats.learning", 1).
		AssertProp("stats.due", 1).
		AssertProp("recent.0.id", lesson.ID).
		AssertProp("reviews.due", 1)
}

func TestBooksListTheirChaptersInOrderAndDeleteTogether(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	course := client.Create(factories.Course.For("user", user))
	for i, title := range []string{"Dos", "Uno"} {
		client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) {
			l.CourseID = &course.ID
			l.Position = int64(1 - i)
			l.Title = title
		})
	}

	client.ActingAs(&user).Get(fmt.Sprintf("/courses/%d", course.ID)).
		AssertInertia("Courses/Show").
		AssertProp("lessons.0.title", "Uno").
		AssertProp("lessons.1.title", "Dos")
	client.ActingAs(&user).Get("/lessons").AssertProp("courses.0.lessons_count", 2).AssertProp("lessons", []any{})

	stranger := client.Create(factories.User.State(factories.StudyingSpanish))
	client.ActingAs(&stranger).Get(fmt.Sprintf("/courses/%d", course.ID)).AssertNotFound()

	client.ActingAs(&user).Delete(fmt.Sprintf("/courses/%d", course.ID)).AssertRedirect("/lessons")
	client.AssertDatabaseCount("lessons", 0)
}
