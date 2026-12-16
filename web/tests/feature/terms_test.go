package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestReadersSaveAWord(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/terms", map[string]any{
		"language": "es",
		"text":     "¡Zorro!",
		"status":   "learning",
		"meaning":  " fox ",
		"context":  "El zorro corre.",
	}).AssertOK().AssertJSON(map[string]any{"text": "zorro", "status": "learning", "meaning": "fox"})

	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "language": "es", "text": "zorro", "meaning": "fox", "context": "El zorro corre."})

	term, _ := model.Query[models.Term]().WhereEq("text", "zorro").First(client.Context())
	if term.DueAt == nil {
		t.Error("a word being learned should be due for review")
	}
}

func TestSavingAWordAgainUpdatesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	term := client.Create(factories.Term.State(factories.Owner(user), factories.Text("zorro")))

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "Zorro", "status": "known"}).
		AssertOK().AssertJSON(map[string]any{"id": term.ID, "status": "known"})

	client.AssertDatabaseCount("terms", 1)
	known, _ := model.Find[models.Term](client.Context(), term.ID)
	if known.KnownAt == nil {
		t.Error("known_at should be set")
	}
}

func TestPhrasesAreSavedAsOneTerm(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "Sin  embargo,", "status": "learning", "meaning": "however"}).
		AssertOK().AssertJSON(map[string]any{"text": "sin embargo"})
}

func TestLinkingAFormToItsLemmaSharesTheStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "fue", "status": "known", "lemma": "Ser"}).
		AssertOK().AssertJSON(map[string]any{"text": "fue", "status": "known", "lemma": "ser"})

	lemma, err := model.Query[models.Term]().WhereEq("text", "ser").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("terms", db.Values{"text": "fue", "lemma_id": lemma.ID})
	client.AssertDatabaseHas("terms", db.Values{"text": "ser", "status": "known"})

	// The lemma counts once: fue doesn't add a second known word.
	client.ActingAs(&user).Get("/dashboard").AssertProp("stats.known", 1)
}

func TestAFormShowsItsLemmasStatusAndMeaning(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lemma := client.Create(factories.Term.State(factories.Owner(user), factories.Text("ir"), factories.Status(models.Known)), func(term *models.Term) {
		term.Meaning = new("to go")
	})
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("fuimos")), func(term *models.Term) {
		term.LemmaID = &lemma.ID
	})
	lesson := client.Create(factories.Lesson.For("user", user))
	model.InsertMany(client.Context(), []models.Sentence{{LessonID: lesson.ID, Text: "Fuimos a casa."}})

	client.ActingAs(&user).Get(fmt.Sprintf("/lessons/%d", lesson.ID)).
		AssertProp("terms.0.text", "fuimos").
		AssertProp("terms.0.status", "known").
		AssertProp("terms.0.meaning", "to go").
		AssertProp("terms.0.lemma", "ir")
}

func TestChangingOnlyTheStatusKeepsTheMeaningAndLemma(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lemma := client.Create(factories.Term.State(factories.Owner(user), factories.Text("ir")))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("fuimos")), func(term *models.Term) {
		term.Meaning = new("we went")
		term.LemmaID = &lemma.ID
	})

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "fuimos", "status": "known"}).
		AssertOK().AssertJSON(map[string]any{"status": "known", "meaning": "we went", "lemma": "ir"})

	client.AssertDatabaseHas("terms", db.Values{"text": "fuimos", "meaning": "we went", "lemma_id": lemma.ID})
	client.AssertDatabaseHas("terms", db.Values{"text": "ir", "status": "known"})
}

func TestAnEmptyMeaningOrLemmaClearsIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lemma := client.Create(factories.Term.State(factories.Owner(user), factories.Text("ir")))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("fuimos")), func(term *models.Term) {
		term.Meaning = new("we went")
		term.LemmaID = &lemma.ID
	})

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "fuimos", "status": "learning", "meaning": " ", "lemma": ""}).
		AssertOK().AssertJSON(map[string]any{"meaning": nil, "lemma": nil})

	client.AssertDatabaseHas("terms", db.Values{"text": "fuimos", "meaning": nil, "lemma_id": nil})
}

func TestSavingAWordValidatesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "x", "status": "mastered"}).AssertInvalid("status")
	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "¿!", "status": "known"}).AssertInvalid("text")
}

func TestForgettingAWordMakesItNewAgain(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	term := client.Create(factories.Term.State(factories.Owner(user)))
	other := client.Create(factories.Term.State(factories.Owner(client.Create(factories.User))))

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/terms/%d", other.ID)).AssertNotFound()
	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/terms/%d", term.ID)).AssertNoContent()
	client.AssertModelMissing(&term)
	client.AssertModelExists(&other)
}

func TestTheVocabularyFiltersByStatusAndSearch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("perro"), factories.Status(models.Known)))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("gato")))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("gatito"), factories.Status(models.Known)))

	client.ActingAs(&user).Get("/vocabulary?status=known&search=GAT").
		AssertOK().
		AssertInertia("Terms/Index").
		AssertProp("terms.data.0.text", "gatito").
		AssertPropMissing("terms.data.1")
}

func TestLookupsReturnWiktionaryDefinitionsAndTheLemma(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).
		Respond("en.wiktionary.org/api/rest_v1/page/definition/fue", httpclienttest.JSON(map[string]any{
			"es": []any{map[string]any{
				"partOfSpeech": "Verb",
				"definitions": []any{map[string]any{
					"definition": `<span class="form-of-definition use-with-mention">third-person singular preterite indicative of <span class="form-of-definition-link"><i class="Latn mention" lang="es"><a rel="mw:WikiLink" href="/wiki/ser#Spanish" title="ser">ser</a></i></span></span>`,
				}},
			}},
			"en": []any{map[string]any{"partOfSpeech": "Noun", "definitions": []any{map[string]any{"definition": "not Spanish"}}}},
		})).
		Respond("en.wiktionary.org/api/rest_v1/page/definition/ser", httpclienttest.JSON(map[string]any{
			"es": []any{map[string]any{"partOfSpeech": "Verb", "definitions": []any{map[string]any{"definition": "to be"}}}},
		}))

	client.ActingAs(&user).GetJSON("/lookup?language=es&word=Fue").
		AssertOK().
		AssertJSON(map[string]any{
			"lemma":             "ser",
			"definitions":       []any{map[string]any{"part_of_speech": "Verb", "text": "third-person singular preterite indicative of ser"}},
			"lemma_definitions": []any{map[string]any{"part_of_speech": "Verb", "text": "to be"}},
		}).
		AssertJSONCount("definitions", 1)
}

func TestLookupsNameTheLemmaByItsPageWithoutStressMarks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).
		Respond("en.wiktionary.org/api/rest_v1/page/definition/*", httpclienttest.JSON(map[string]any{
			"ru": []any{map[string]any{"partOfSpeech": "Verb", "definitions": []any{map[string]any{
				"definition": `first-person plural of <span class="form-of-definition-link"><i class="Cyrl mention" lang="ru"><a rel="mw:WikiLink" href="/wiki/%D1%80#Russian" title="разговаривать">разгова́ривать</a></i></span>`,
			}}}},
		}))

	client.ActingAs(&user).GetJSON("/lookup?language=ru&word=разговариваем").AssertOK().AssertJSON(map[string]any{"lemma": "разговаривать"})
}

func TestLookupsOfUnknownWordsAreEmpty(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).Respond("*", httpclienttest.Status(404))

	client.ActingAs(&user).GetJSON("/lookup?language=es&word=xyzzy").AssertOK().AssertJSON(map[string]any{"lemma": ""}).AssertJSONCount("definitions", 0).AssertJSONCount("lemma_definitions", 0)
}

func TestReviewsShowTheWordsThatAreDue(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("due")))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("later")), func(term *models.Term) {
		term.DueAt = new(time.Now().Add(48 * time.Hour))
	})
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("known"), factories.Status(models.Known)))

	client.ActingAs(&user).Get("/review").
		AssertOK().
		AssertInertia("Reviews/Index").
		AssertProp("cards.0.text", "due").
		AssertPropMissing("cards.1").
		AssertProp("reviews.due", 1)
}

func TestAnsweringAReviewSchedulesTheNextOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	term := client.Create(factories.Term.State(factories.Owner(user)))
	client.Freeze()

	client.ActingAs(&user).PostJSON("/reviews", map[string]any{"term_id": term.ID, "rating": 3}).
		AssertOK().
		AssertJSON(map[string]any{"srs_interval": 1, "srs_reps": 1, "status": "learning"})

	client.AssertDatabaseCount("reviews", 1)
	reviewed, _ := model.Find[models.Term](client.Context(), term.ID)
	if reviewed.DueAt == nil || reviewed.DueAt.Sub(*reviewed.LastReviewedAt) != 24*time.Hour {
		t.Errorf("due_at = %v, last reviewed %v", reviewed.DueAt, reviewed.LastReviewedAt)
	}
}

func TestAMatureCardBecomesAKnownWord(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	term := client.Create(factories.Term.State(factories.Owner(user)), func(term *models.Term) {
		term.SRSInterval = 20
		term.SRSReps = 4
		term.SRSEase = 2.5
	})

	client.ActingAs(&user).PostJSON("/reviews", map[string]any{"term_id": term.ID, "rating": 3}).AssertOK()

	client.AssertDatabaseHas("terms", db.Values{"id": term.ID, "status": "known", "srs_interval": 50})
}

func TestUsersCannotReviewOtherPeoplesWords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	other := client.Create(factories.Term.State(factories.Owner(client.Create(factories.User))))

	client.ActingAs(&user).PostJSON("/reviews", map[string]any{"term_id": other.ID, "rating": 4}).AssertNotFound()
	client.ActingAs(&user).PostJSON("/reviews", map[string]any{"term_id": other.ID, "rating": 9}).AssertInvalid("rating")
}
