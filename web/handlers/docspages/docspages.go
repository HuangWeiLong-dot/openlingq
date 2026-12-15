// Package docspages serves the documentation's pages (package docs): as an
// Inertia page for people, and as Markdown for AI agents, at the page's URL
// with ".md" added or when asked for with "Accept: text/markdown".
package docspages

import (
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/docs"
	"app/i18n"
	"app/seo"
	"app/services"
)

const editURL = "https://github.com/alexisbcz/openlingq/edit/main/web/resources/docs/"

type link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func Show(r *web.Request) *web.Response {
	site, err := services.From(r).Docs.Site()
	if err != nil {
		return web.Fail(err)
	}
	locale := i18n.FromRequest(r)

	slug, markdown := strings.CutSuffix(r.PathValue("slug"), ".md")
	// The introduction's Markdown is /docs/index.md; a section's overview may
	// be asked for as reading/index.md too.
	if markdown && slug == "index" {
		slug = ""
	} else if markdown {
		slug = strings.TrimSuffix(slug, "/index")
	}
	page, ok := site.Page(slug, locale)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	origin := config.From(r).App.URL
	if markdown || strings.Contains(r.Header.Get("Accept"), "text/markdown") {
		return web.Text(docs.Markdown(page, origin)).WithHeader("Content-Type", "text/markdown; charset=utf-8")
	}

	title := site.Title(locale)
	if page.Slug != "" {
		title = page.Title + " · " + title
	}
	crumbs := [][2]string{{site.Title(locale), "/docs"}}
	if page.Slug != "" {
		crumbs = append(crumbs, [2]string{page.Title, page.URL()})
	}
	head.Merge(r, head.Head{
		Title:       title,
		Description: page.Description,
		Type:        "article",
		Links:       []head.Link{{Rel: "alternate", Type: "text/markdown", Href: page.MarkdownURL()}},
		Schemas: []head.Schema{
			seo.Breadcrumbs(r, crumbs...),
			jsonld.Thing{"@type": "TechArticle", "headline": page.Title, "description": page.Description, "inLanguage": string(page.Locale)},
		},
	})

	prev, next := site.Neighbours(page.Slug, locale)
	prefix := i18n.PathPrefix(r)

	return inertia.Render("Docs/Show", inertia.Props{
		"slug": page.Slug,
		"page": map[string]any{
			"file":        page.File,
			"locale":      page.Locale,
			"title":       page.Title,
			"description": page.Description,
			"url":         prefix + page.URL(),
			"markdownUrl": page.MarkdownURL(),
			"editUrl":     editURL + page.File,
			"toc":         page.TOC,
		},
		"docs": map[string]any{
			"title":  site.Title(locale),
			"tree":   prefixed(site.Tree(locale), prefix),
			"origin": origin,
		},
		"neighbours": map[string]*link{"prev": linkTo(prev, prefix), "next": linkTo(next, prefix)},
	})
}

func linkTo(page *docs.Page, prefix string) *link {
	if page == nil {
		return nil
	}

	return &link{Title: page.Title, URL: prefix + page.URL()}
}

// prefixed returns the sidebar with its links in the page's language.
func prefixed(nodes []docs.Node, prefix string) []docs.Node {
	if prefix == "" {
		return nodes
	}

	out := make([]docs.Node, len(nodes))
	for i, node := range nodes {
		if node.URL != "" {
			node.URL = prefix + node.URL
		}
		node.Children = prefixed(node.Children, prefix)
		out[i] = node
	}

	return out
}
