package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const line = "Где ты работаешь, если не секрет?"

func TestReadersMineTheSentenceAPhraseIsIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language":    "ru",
		"text":        "если не секрет",
		"sentence":    line,
		"phrase":      "если не секрет",
		"translation": "Where do you work, if you don't mind me asking?",
	}).AssertOK().
		AssertJSONPath("term.text", "если не секрет").
		AssertJSONPath("term.status", "learning").
		AssertJSONPath("sentence.phrase", "если не секрет")

	term, err := model.Query[models.Term]().WhereEq("text", "если не секрет").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("mined_sentences", db.Values{
		"term_id":     term.ID,
		"user_id":     user.ID,
		"text":        line,
		"translation": "Where do you work, if you don't mind me asking?",
		"own":         false,
	})

	// Mining it again updates the translation instead of adding a copy.
	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "ru", "text": "если не секрет", "sentence": line, "translation": "",
	}).AssertOK()
	client.AssertDatabaseCount("mined_sentences", 1)
	client.AssertDatabaseHas("mined_sentences", db.Values{"text": line, "translation": nil})
}

func TestOwnSentencesMustUseThePhrase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "ru", "text": "если не секрет", "sentence": "Куда ты едешь?", "own": true,
	}).AssertInvalid("sentence")

	// Any case, and punctuation between the words, still counts.
	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "ru", "text": "работаешь если", "sentence": line, "own": true,
	}).AssertOK().AssertJSONPath("sentence.phrase", "работаешь, если")
	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "ru", "text": "если не секрет", "sentence": "Куда ты едешь, Если Не Секрет?", "own": true,
	}).AssertOK().AssertJSONPath("sentence.phrase", "Если Не Секрет")
}

func TestSentencesForAFormGoToItsLemmasCard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.ActingAs(&user).PostJSON("/terms", map[string]any{"language": "es", "text": "fue", "status": "learning", "lemma": "ser"}).AssertOK()

	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "es", "text": "fue", "sentence": "Ayer fue un buen día.", "phrase": "fue",
	}).AssertOK()

	lemma, err := model.Query[models.Term]().WhereEq("text", "ser").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("mined_sentences", db.Values{"term_id": lemma.ID, "phrase": "fue"})
}

func TestReviewsBringTheMinedSentences(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "es", "text": "si no es molestia", "sentence": "¿Dónde trabajas, si no es molestia?",
	}).AssertOK()

	client.ActingAs(&user).Get("/review").
		AssertOK().
		AssertProp("cards.0.text", "si no es molestia").
		AssertProp("cards.0.sentences.0.phrase", "si no es molestia")
}

func TestPeopleRemoveOnlyTheirOwnSentences(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	other := client.Create(factories.User.State(factories.StudyingSpanish))
	client.ActingAs(&user).PostJSON("/sentences", map[string]any{
		"language": "es", "text": "vale", "sentence": "Vale, nos vemos.",
	}).AssertOK()
	sentence, err := model.Query[models.MinedSentence]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/sentences/%d", sentence.ID)

	client.ActingAs(&other).DeleteJSON(path, nil).AssertNotFound()
	client.ActingAs(&user).DeleteJSON(path, nil).AssertNoContent()
	client.AssertDatabaseCount("mined_sentences", 0)
}
