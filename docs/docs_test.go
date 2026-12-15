package docs

import (
	"strings"
	"testing"
	"testing/fstest"

	"app/i18n"
)

func page(title, body string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("---\ntitle: " + title + "\ndescription: About " + title + ".\n---\n\n" + body)}
}

var site = fstest.MapFS{
	"meta.json":            {Data: []byte(`{"title": "Documentation", "pages": ["---Start---", "index", "guide", "---More---", "faq"]}`)},
	"meta.fr.json":         {Data: []byte(`{"title": "Documentation", "pages": ["---Débuter---", "index", "guide", "---Plus---", "faq"]}`)},
	"index.mdx":            page("Introduction", "Hello.\n"),
	"index.fr.mdx":         page("Présentation", "Bonjour.\n"),
	"faq.mdx":              page("FAQ", "## Is it free?\n\nYes.\n"),
	"guide/meta.json":      {Data: []byte(`{"title": "Guide", "pages": ["index", "second"]}`)},
	"guide/index.mdx":      page("Guide", "## Start here\n\n```bash\n## not a heading\n```\n\n## Start here\n\n### `get_lesson`\n"),
	"guide/second.mdx":     page("Second", "Text.\n"),
	"guide/zeta.mdx":       page("Zeta", "Unlisted pages come last.\n"),
	"guide/second.fr.mdx":  page("Deuxième", "Texte.\n"),
	"guide/second.es.mdx":  page("Segunda", "Texto.\n"),
	"guide/not-a-page.txt": {Data: []byte("ignored")},
}

func load(t *testing.T) *Site {
	t.Helper()
	s, err := Load(site)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestPagesFallBackToEnglish(t *testing.T) {
	s := load(t)

	if p, _ := s.Page("guide/second", i18n.French); p.Title != "Deuxième" || p.Locale != i18n.French {
		t.Errorf("French page = %q in %s", p.Title, p.Locale)
	}
	if p, _ := s.Page("faq", i18n.French); p.Title != "FAQ" || p.Locale != i18n.English {
		t.Errorf("untranslated page = %q in %s, want the English one", p.Title, p.Locale)
	}
	if p, _ := s.Page("guide", i18n.English); p.URL() != "/docs/guide" || p.File != "guide/index.mdx" {
		t.Errorf("guide = %s from %s", p.URL(), p.File)
	}
	if _, ok := s.Page("missing", i18n.English); ok {
		t.Error("found a page that does not exist")
	}
}

func TestTheSidebarFollowsMetaFiles(t *testing.T) {
	s := load(t)

	var titles []string
	var walk func([]Node)
	walk = func(nodes []Node) {
		for _, n := range nodes {
			titles = append(titles, n.Type+":"+n.Title)
			walk(n.Children)
		}
	}
	walk(s.Tree(i18n.French))

	want := "separator:Débuter page:Présentation folder:Guide page:Guide page:Deuxième page:Zeta separator:Plus page:FAQ"
	if got := strings.Join(titles, " "); got != want {
		t.Errorf("tree = %s\nwant %s", got, want)
	}
	if prev, next := s.Neighbours("guide/second", i18n.English); prev.Title != "Guide" || next.Title != "Zeta" {
		t.Errorf("neighbours = %v, %v", prev, next)
	}
}

func TestHeadingsGetUniqueIDs(t *testing.T) {
	p, _ := load(t).Page("guide", i18n.English)

	want := []Heading{{2, "Start here", "start-here"}, {2, "Start here", "start-here-1"}, {3, "get_lesson", "get-lesson"}}
	if len(p.TOC) != len(want) {
		t.Fatalf("toc = %v", p.TOC)
	}
	for i := range want {
		if p.TOC[i] != want[i] {
			t.Errorf("toc[%d] = %v, want %v", i, p.TOC[i], want[i])
		}
	}
}

func TestComponentsBecomeMarkdown(t *testing.T) {
	mdx := `Press <Kbd>Space</Kbd>. See [tools](/docs/mcp/tools#get-lesson) and [home](/).

<Callout type="warn" title="Careful">

Keep the token at https://openlingq.example.com/settings/tokens.

</Callout>

<Tabs>

<Tab value="Docker">

` + "```bash\ndocker compose up\n```" + `

</Tab>

</Tabs>

<Cards>

<Card title="Quickstart" href="/docs/quickstart" icon="rocket">

Your first lesson.

</Card>

</Cards>

<TypeTable>

<Field name="APP_URL" type="string" default="http://localhost:8000" required>

The public URL | address.

</Field>

</TypeTable>
`
	got := Markdown(&Page{Slug: "x", Title: "X", Description: "An x.", Body: mdx}, "https://lingq.test")

	for _, want := range []string{
		"# X\n\n> An x.\n\nSource: https://lingq.test/docs/x\n",
		"Press `Space`. See [tools](https://lingq.test/docs/mcp/tools.md#get-lesson) and [home](https://lingq.test/).",
		"> **Warning: Careful**\n>\n> Keep the token at https://lingq.test/settings/tokens.\n\n",
		"**Docker**\n\n```bash\ndocker compose up\n```",
		"- [Quickstart](https://lingq.test/docs/quickstart.md): Your first lesson.",
		"| `APP_URL` (required) | `string` | `http://localhost:8000` | The public URL \\| address. |",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("markdown lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<") {
		t.Errorf("markdown kept a tag:\n%s", got)
	}
}

func TestSearchCutsPagesIntoSections(t *testing.T) {
	entries := load(t).Search(i18n.English)

	var faq []Entry
	for _, e := range entries {
		if e.Page == "FAQ" {
			faq = append(faq, e)
		}
	}
	if len(faq) != 2 || faq[1].URL != "/docs/faq#is-it-free" || faq[1].Text != "Yes." {
		t.Errorf("faq entries = %+v", faq)
	}
}
