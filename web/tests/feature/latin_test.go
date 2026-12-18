package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/database/factories"
	"app/tests"
)

func TestLatinHasAPageInEveryLanguage(t *testing.T) {
	client := indexed(t)

	client.Get("/learn/latin").AssertOK().AssertTitle("Learn Latin by reading · OpenLingQ").AssertProp("language.code", "la")
	client.Get("/fr/learn/latin").AssertOK().AssertTitle("Apprendre le latin en lisant · OpenLingQ")
	client.Get("/es/learn/latin").AssertOK().AssertProp("faq.0.question", "¿Puedo aprender latín con OpenLingQ?")
}

func TestLatinWordsAreSavedWithoutTheirMacrons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "la", "text": "Rōmā", "status": "learning", "meaning": "from Rome"}).
		AssertOK().AssertJSON(map[string]any{"text": "roma"})
	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "la", "text": "Roma", "status": "known"}).AssertOK()

	client.AssertDatabaseCount("terms", 1)
	client.AssertDatabaseHas("terms", db.Values{"user_id": user.ID, "language": "la", "text": "roma", "status": "known"})
}

func TestLatinLookupsSearchTheDictionaryWithoutMacrons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	httpclienttest.New(client).
		Respond("en.wiktionary.org/api/rest_v1/page/definition/puella", httpclienttest.JSON(map[string]any{
			"la": []any{map[string]any{"partOfSpeech": "Noun", "definitions": []any{map[string]any{"definition": "girl"}}}},
		})).
		Respond("*", httpclienttest.Status(404))

	client.ActingAs(&user).GetJSON("/lookup?language=la&word=puellā").AssertOK().
		AssertJSON(map[string]any{"definitions": []any{map[string]any{"part_of_speech": "Noun", "text": "girl"}}})
}
