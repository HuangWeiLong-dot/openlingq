package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestGuestsGetNoSetupGuide(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertPropMissing("onboarding")
}

func TestNewReadersStartTheGuideByPickingALanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertProp("onboarding.steps.0.key", "language").
		AssertProp("onboarding.steps.0.done", false).
		AssertProp("onboarding.done", 0).
		AssertProp("onboarding.total", 5).
		AssertProp("onboarding.complete", false)
}

func TestGuideStepsTickOffAsTheReaderGoes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.steps.0.done", true).
		AssertProp("onboarding.steps.1.done", false).
		AssertProp("onboarding.steps.2.href", "/lessons").
		AssertProp("onboarding.done", 1)

	lesson := client.Create(factories.Lesson.For("user", user))
	client.Create(factories.Lesson.For("user", user), func(l *models.Lesson) { l.Language = "fr" })
	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.steps.1.done", true).
		AssertProp("onboarding.steps.2.href", fmt.Sprintf("/lessons/%d", lesson.ID)).
		AssertProp("onboarding.lessons", 1).
		AssertProp("onboarding.done", 2)

	word := client.Create(factories.Term.State(factories.Owner(user)))
	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.steps.2.done", true).
		AssertProp("onboarding.done", 3)

	client.CreateMany(9, factories.Term.State(factories.Owner(user), factories.Status(models.Known)))
	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.known", 9).
		AssertProp("onboarding.steps.3.done", false)
	client.Create(factories.Term.State(factories.Owner(user), factories.Status(models.Known)))
	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.steps.3.done", true).
		AssertProp("onboarding.done", 4)

	model.Create(client.Context(), &models.Review{UserID: user.ID, TermID: word.ID, Rating: 3, ReviewedAt: client.Now()})
	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.steps.4.done", true).
		AssertProp("onboarding.extras.0.key", "assistant").
		AssertProp("onboarding.extras.0.done", false).
		AssertProp("onboarding.done", 5).
		AssertProp("onboarding.complete", true)

	model.Create(client.Context(), &models.APIToken{UserID: user.ID, Name: "Claude", TokenHash: "hash"})
	client.ActingAs(&user).Get("/dashboard").AssertProp("onboarding.extras.0.done", true)
}

func TestReadersDismissTheGuideForGood(t *testing.T) {
	client := tests.New(t).Freeze()
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).Post("/onboarding/dismissal", nil).AssertRedirect("/")
	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "onboarding_dismissed_at": client.Now()})

	user, _ = model.Query[models.User]().Find(client.Context(), user.ID)
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertPropMissing("onboarding")
}

func TestTheGuideGoesAwayOnceFinishedAndClosed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Lesson.For("user", user))
	word := client.Create(factories.Term.State(factories.Owner(user)))
	client.CreateMany(10, factories.Term.State(factories.Owner(user), factories.Status(models.Known)))
	model.Create(client.Context(), &models.Review{UserID: user.ID, TermID: word.ID, Rating: 3, ReviewedAt: client.Now()})

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("onboarding.complete", true).
		AssertProp("onboarding.known", 10)

	client.ActingAs(&user).Post("/onboarding/dismissal", nil)
	user, _ = model.Query[models.User]().Find(client.Context(), user.ID)
	client.ActingAs(&user).Get("/lessons").AssertOK().AssertPropMissing("onboarding")
}

func TestReadersWhoHadFinishedTheGuideFindItDismissed(t *testing.T) {
	client := tests.New(t)
	finish := func(user models.User, review bool) {
		client.Create(factories.Lesson.For("user", user))
		word := client.Create(factories.Term.State(factories.Owner(user)))
		client.CreateMany(10, factories.Term.State(factories.Owner(user), factories.Status(models.Known)))
		if review {
			model.Create(client.Context(), &models.Review{UserID: user.ID, TermID: word.ID, Rating: 3, ReviewedAt: client.Now()})
		}
	}
	finished := client.Create(factories.User.State(factories.StudyingSpanish))
	finish(finished, true)
	unreviewed := client.Create(factories.User.State(factories.StudyingSpanish))
	finish(unreviewed, false)
	newcomer := client.Create(factories.User)

	runMigration(t, client, "2026_12_15_140000_dismiss_finished_onboarding")

	if finished, _ = model.Query[models.User]().Find(client.Context(), finished.ID); finished.OnboardingDismissedAt == nil {
		t.Error("the finished guide wasn't dismissed")
	}
	client.ActingAs(&finished).Get("/dashboard").AssertPropMissing("onboarding")
	client.AssertDatabaseHas("users", map[string]any{"id": unreviewed.ID, "onboarding_dismissed_at": nil})
	client.AssertDatabaseHas("users", map[string]any{"id": newcomer.ID, "onboarding_dismissed_at": nil})
	client.ActingAs(&unreviewed).Get("/dashboard").AssertProp("onboarding.done", 4)
}

func runMigration(t *testing.T, client *laraveltest.Client, name string) {
	t.Helper()

	for _, migration := range migrations.All {
		if migration.Name == name {
			if err := migration.Run(client.Context()); err != nil {
				t.Fatal(err)
			}

			return
		}
	}
	t.Fatalf("no migration %s", name)
}
