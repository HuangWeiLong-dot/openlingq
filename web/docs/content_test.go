package docs

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"app/i18n"
	"app/resources"
)

var docsLink = regexp.MustCompile(`(?:\]\(|href=")(/docs[^)"\s]*)`)

// Every link between pages leads to a page, and to a heading of it, in each
// language.
func TestTheDocsLinksResolve(t *testing.T) {
	site, err := Load(resources.Docs)
	if err != nil {
		t.Fatal(err)
	}

	for _, locale := range i18n.Locales {
		for _, page := range site.Pages(locale) {
			for _, m := range docsLink.FindAllStringSubmatch(page.Body, -1) {
				path, anchor, _ := strings.Cut(m[1], "#")
				target, ok := site.Page(strings.TrimPrefix(strings.TrimPrefix(path, "/docs"), "/"), locale)
				if !ok {
					t.Errorf("%s links to %s, which does not exist", page.File, m[1])
					continue
				}
				if anchor != "" && !slices.ContainsFunc(target.TOC, func(h Heading) bool { return h.ID == anchor }) {
					t.Errorf("%s links to %s, which has no heading #%s", page.File, target.File, anchor)
				}
			}
		}
	}
}
