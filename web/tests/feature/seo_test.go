package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func indexed(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"SEARCH_INDEXING": "true"}))
}

func TestServersStayOutOfSearchResultsByDefault(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertMeta("robots", "noindex, nofollow")
	client.Get("/robots.txt").AssertOK().AssertSee("Disallow: /\n")
	client.Get("/sitemap.xml").AssertNotFound()
}

func TestTheHomePageDescribesItselfToSearchEngines(t *testing.T) {
	client := indexed(t)

	client.Get("/").
		AssertOK().
		AssertTitle("OpenLingQ: the free, open source LingQ alternative").
		AssertMetaMissing("robots").
		AssertLink("canonical", "http://localhost:8000/").
		AssertMeta("og:locale", "en_US").
		AssertSchema("SoftwareApplication").
		AssertSchema("FAQPage").
		AssertSchema("WebSite").
		AssertProp("faq.0.question", "Is OpenLingQ free?").
		AssertProp("seo.prefix", "")
}

func TestPublicPagesHaveAnAddressInEveryLanguage(t *testing.T) {
	client := indexed(t)

	client.Get("/fr/pricing").
		AssertOK().
		AssertInertia("Pricing").
		AssertTitle("Tarifs : gratuit en auto-hébergement · OpenLingQ").
		AssertLink("canonical", "http://localhost:8000/fr/pricing").
		AssertMeta("og:locale", "fr_FR").
		AssertProp("locale", "fr").
		AssertProp("seo.prefix", "/fr").
		AssertProp("seo.alternates.en", "/pricing").
		AssertProp("seo.alternates.es", "/es/pricing").
		AssertSee(`hreflang="x-default"`)

	client.Get("/es").AssertOK().AssertInertia("Welcome").AssertProp("locale", "es").AssertLink("canonical", "http://localhost:8000/es")
	client.Get("/es/docs/mcp/tools").AssertOK().AssertProp("page.url", "/es/docs/mcp/tools").AssertProp("docs.tree.1.url", "/es/docs")
}

func TestThePrefixWinsOverTheLanguageCookie(t *testing.T) {
	client := indexed(t)

	client.WithCookie("locale", "es").Get("/fr").AssertOK().AssertProp("locale", "fr")
}

func TestEachLanguageHasAPage(t *testing.T) {
	client := indexed(t)

	client.Get("/learn").AssertOK().AssertInertia("Learn/Index").AssertProp("languages.0.slug", "arabic")
	client.Get("/learn/japanese").
		AssertOK().
		AssertInertia("Learn/Show").
		AssertTitle("Learn Japanese by reading · OpenLingQ").
		AssertProp("language.code", "ja").
		AssertProp("language.spaceless", true).
		AssertSchema("BreadcrumbList").
		AssertSchema("FAQPage")
	client.Get("/fr/learn/japanese").AssertOK().AssertTitle("Apprendre le japonais en lisant · OpenLingQ")
	client.Get("/es/learn/arabic").AssertOK().AssertProp("faq.0.question", "¿Puedo aprender árabe con OpenLingQ?")
	client.Get("/learn/klingon").AssertNotFound()
}

func TestTheSitemapListsEveryPublicPageInEveryLanguage(t *testing.T) {
	client := indexed(t)

	sitemap := client.Get("/sitemap.xml").AssertOK().AssertHeaderContains("Content-Type", "application/xml")
	for _, loc := range []string{"<loc>http://localhost:8000/</loc>", "<loc>http://localhost:8000/fr</loc>", "<loc>http://localhost:8000/es/learn/thai</loc>", "<loc>http://localhost:8000/fr/docs/mcp/tools</loc>"} {
		sitemap.AssertSee(loc)
	}
	sitemap.AssertSee(`hreflang="x-default" href="http://localhost:8000/pricing"`)

	client.Get("/robots.txt").AssertOK().AssertSee("Disallow: /dashboard").AssertSee("Sitemap: http://localhost:8000/sitemap.xml")
}

func TestPrivatePagesAreNotIndexed(t *testing.T) {
	client := indexed(t)
	user := client.Create(factories.User.State(factories.StudyingSpanish))

	client.Get("/login").AssertOK().AssertMeta("robots", "noindex, follow")
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertMeta("robots", "noindex, follow")
	client.Get("/learn/klingon").AssertMeta("robots", "noindex, follow")
}

func TestFrenchLanguageNamesTakeTheirArticle(t *testing.T) {
	client := indexed(t)

	title := client.Get("/fr/learn/spanish").AssertOK().Prop[string]("faq.0.question")
	if !strings.Contains(title, "l’espagnol") {
		t.Errorf("question = %q", title)
	}
}
