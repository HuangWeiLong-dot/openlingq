package feature_test

import (
	"strings"
	"testing"

	"app/tests"
)

func TestTheDocsIntroductionRenders(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "en").Get("/docs").
		AssertOK().
		AssertInertia("Docs/Show").
		AssertProp("slug", "").
		AssertProp("locale", "en").
		AssertProp("page.locale", "en").
		AssertProp("page.file", "index.mdx").
		AssertProp("page.title", "Introduction").
		AssertProp("page.markdownUrl", "/docs/index.md").
		AssertProp("docs.tree.0.type", "separator").
		AssertProp("neighbours.prev", nil)
}

func TestADocsPageRendersWithItsNeighbours(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "en").Get("/docs/mcp/tools").
		AssertOK().
		AssertInertia("Docs/Show").
		AssertProp("slug", "mcp/tools").
		AssertProp("page.file", "mcp/tools.mdx").
		AssertProp("page.editUrl", "https://github.com/alexisbcz/openlingq/edit/main/web/resources/docs/mcp/tools.mdx").
		AssertProp("neighbours.prev.url", "/docs/mcp/clients").
		AssertProp("neighbours.next.url", "/docs/mcp/prompts").
		AssertTitle("Tools reference · Documentation · OpenLingQ")
}

func TestDocsFollowTheReadersLanguage(t *testing.T) {
	client := tests.New(t)

	client.WithCookie("locale", "fr").Get("/docs/quickstart").
		AssertOK().
		AssertProp("locale", "fr").
		AssertProp("page.locale", "fr").
		AssertProp("page.file", "quickstart.fr.mdx")
}

func TestUnknownDocsPagesAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/docs/nope").AssertNotFound()
	client.Get("/docs/reading/nope.md").AssertNotFound()
	client.Get("/docs/reading/index").AssertNotFound()
}

func TestLlmsTxtListsEveryPage(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/llms.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("# OpenLingQ").
		AssertSee("/docs/index.md").
		AssertSee("/docs/quickstart.md").
		AssertSee("/docs/mcp/tools.md").
		AssertSee("/docs/self-hosting/docker.md")

	if strings.Contains(string(res.Body), "<Callout") {
		t.Error("llms.txt kept MDX")
	}

	client.Get("/llms-full.txt").AssertOK().AssertSee("# Quickstart").AssertSee("# Tools reference").AssertDontSee("<Callout")
}

func TestEachDocsPageIsMarkdownForAgents(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept-Language", "en").Get("/docs/quickstart.md").
		AssertOK().
		AssertHeader("Content-Type", "text/markdown; charset=utf-8").
		AssertSee("# Quickstart").
		AssertSee("Source: ").
		AssertDontSee("<Step>")

	client.WithHeader("Accept-Language", "en").Get("/docs/index.md").AssertOK().AssertSee("# Introduction")
	client.WithHeader("Accept-Language", "en").Get("/docs/reading/index.md").AssertOK().AssertSee("/docs/reading")

	client.WithHeader("Accept", "text/markdown").WithHeader("Accept-Language", "en").Get("/docs/mcp").
		AssertOK().
		AssertHeader("Content-Type", "text/markdown; charset=utf-8")
}

func TestTheDocsSearchIndexIsInTheReadersLanguage(t *testing.T) {
	client := tests.New(t)

	client.WithCookie("locale", "es").Get("/docs/search.json").
		AssertOK().
		AssertHeader("Content-Type", "application/json").
		AssertSee(`"url":"/docs/quickstart"`).
		AssertSee(`"page":"Inicio rápido"`)
}
