package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCreateAnAPITokenThatIsShownOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	token := client.ActingAs(&user).Post("/settings/tokens", url.Values{"name": {"Claude Desktop"}}).
		AssertOK().
		AssertInertia("Settings/Tokens").
		Flash[string]("token")
	if !strings.HasPrefix(token, "olq_") {
		t.Fatalf("token = %q", token)
	}
	stored, _ := model.Query[models.APIToken]().WhereEq("user_id", user.ID).Sole(client.Context())
	if stored.Name != "Claude Desktop" || stored.TokenHash == token {
		t.Errorf("stored = %+v", stored)
	}

	client.ActingAs(&user).Get("/settings/tokens").
		AssertProp("tokens.0.name", "Claude Desktop").
		AssertPropMissing("tokens.0.token_hash").
		AssertPropMissing("flash.token")
}

func TestUsersRevokeTheirTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	token := mcpToken(t, client, user)
	stored, _ := model.Query[models.APIToken]().WhereEq("user_id", user.ID).Sole(client.Context())

	client.ActingAs(&user).Delete("/settings/tokens/" + itoa(stored.ID)).AssertRedirect("/settings/tokens")

	client.WithToken(token).PostJSON("/mcp", rpc(1, "ping", nil)).AssertUnauthorized()
}

func TestTheMCPServerNeedsAToken(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/mcp", rpc(1, "initialize", nil)).AssertUnauthorized()
	client.WithToken("olq_wrong").PostJSON("/mcp", rpc(1, "initialize", nil)).AssertUnauthorized()
}

func TestTheMCPServerInitializesAndListsItsTools(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	mcp := client.WithToken(mcpToken(t, client, user))

	mcp.PostJSON("/mcp", rpc(1, "initialize", map[string]any{"protocolVersion": "2025-03-26", "capabilities": map[string]any{}})).
		AssertOK().
		AssertJSON(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{
			"protocolVersion": "2025-03-26",
			"serverInfo":      map[string]any{"name": "openlingq"},
		}})

	mcp.PostJSON("/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}).AssertAccepted()

	mcp.PostJSON("/mcp", rpc(2, "tools/list", nil)).
		AssertOK().
		AssertJSONPath("result.tools.0.name", "get_progress").
		AssertJSONCount("result.tools", 6)

	mcp.PostJSON("/mcp", rpc(3, "resources/list", nil)).AssertJSONPath("error.code", -32601)
}

func TestAssistantsReadTheUsersWordsAndProgress(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("casa"), factories.Status(models.Known)))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("perro")))
	client.Create(factories.Term.State(factories.Owner(client.Create(factories.User)), factories.Text("ajeno"), factories.Status(models.Known)))
	mcp := client.WithToken(mcpToken(t, client, user))

	mcp.PostJSON("/mcp", rpc(1, "tools/call", map[string]any{"name": "get_progress", "arguments": map[string]any{}})).
		AssertOK().
		AssertJSON(map[string]any{"result": map[string]any{
			"isError":           false,
			"structuredContent": map[string]any{"language": "es", "known_words": 1, "learning_words": 1},
		}})

	mcp.PostJSON("/mcp", rpc(2, "tools/call", map[string]any{"name": "list_words", "arguments": map[string]any{"status": "known"}})).
		AssertJSON(map[string]any{"result": map[string]any{"structuredContent": map[string]any{
			"total": 1,
			"words": []any{map[string]any{"word": "casa", "status": "known"}},
		}}}).
		AssertJSONCount("result.structuredContent.words", 1)
}

func TestAssistantsCreateLessonsAndMarkWords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	mcp := client.WithToken(mcpToken(t, client, user))

	res := mcp.PostJSON("/mcp", rpc(1, "tools/call", map[string]any{"name": "create_lesson", "arguments": map[string]any{
		"title": "Un día en la playa",
		"text":  "Hoy vamos a la playa. Hace sol.\n\nNadamos mucho.",
	}})).AssertOK().AssertJSONPath("result.isError", false)

	lesson, err := model.Query[models.Lesson]().WhereEq("user_id", user.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertJSONPath("result.structuredContent.url", "http://example.com/lessons/"+itoa(lesson.ID))
	client.AssertDatabaseCount("sentences", 3)

	mcp.PostJSON("/mcp", rpc(2, "tools/call", map[string]any{"name": "get_lesson", "arguments": map[string]any{"id": lesson.ID}})).
		AssertJSONPath("result.structuredContent.text", "Hoy vamos a la playa. Hace sol.\n\nNadamos mucho.")

	mcp.PostJSON("/mcp", rpc(3, "tools/call", map[string]any{"name": "mark_words", "arguments": map[string]any{
		"words": []string{"Hoy", "playa"}, "status": "known",
	}})).AssertJSONPath("result.structuredContent.marked", 2)
	client.AssertDatabaseCount("terms", 2)

	mcp.PostJSON("/mcp", rpc(4, "tools/call", map[string]any{"name": "create_lesson", "arguments": map[string]any{"title": "", "text": ""}})).
		AssertJSONPath("result.isError", true)
}

func TestMarkingWordsKeepsTheirMeaningAndLemma(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	lemma := client.Create(factories.Term.State(factories.Owner(user), factories.Text("ir")))
	client.Create(factories.Term.State(factories.Owner(user), factories.Text("fuimos")), func(term *models.Term) {
		term.Meaning = new("we went")
		term.LemmaID = &lemma.ID
	})
	mcp := client.WithToken(mcpToken(t, client, user))

	mcp.PostJSON("/mcp", rpc(1, "tools/call", map[string]any{"name": "mark_words", "arguments": map[string]any{
		"words": []string{"fuimos"}, "status": "known",
	}})).AssertJSONPath("result.structuredContent.marked", 1)

	client.AssertDatabaseHas("terms", db.Values{"text": "fuimos", "status": "known", "meaning": "we went", "lemma_id": lemma.ID})
	client.AssertDatabaseHas("terms", db.Values{"text": "ir", "status": "known"})
}

func TestAssistantsCannotReadOtherPeoplesLessons(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	other := client.Create(factories.Lesson)
	mcp := client.WithToken(mcpToken(t, client, user))

	mcp.PostJSON("/mcp", rpc(1, "tools/call", map[string]any{"name": "get_lesson", "arguments": map[string]any{"id": other.ID}})).
		AssertJSONPath("result.isError", true)
}

func TestAssistantLessonsAreLimitedInCharactersNotBytes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))
	mcp := client.WithToken(mcpToken(t, client, user))
	create := func(text string) *webtest.Response {
		return mcp.PostJSON("/mcp", rpc(1, "tools/call", map[string]any{"name": "create_lesson", "arguments": map[string]any{
			"title": "Saludos", "text": text,
		}}))
	}

	// 190,000 characters, but 218,500 bytes.
	create(strings.Repeat("¿Qué tal, señorita? ", 9_500)).AssertJSONPath("result.isError", false)
	create(strings.Repeat("a", 200_001)).AssertJSONPath("result.isError", true)
}

func mcpToken(t *testing.T, client *laraveltest.Client, user models.User) string {
	t.Helper()

	return client.ActingAs(&user).Post("/settings/tokens", url.Values{"name": {"test"}}).Flash[string]("token")
}

func rpc(id int, method string, params map[string]any) map[string]any {
	msg := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}

	return msg
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
