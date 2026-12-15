package docs

import (
	"fmt"
	"regexp"
	"strings"

	"app/i18n"
)

// Entry is a searchable piece of the documentation: a page's introduction,
// or one of its sections.
type Entry struct {
	URL string `json:"url"`
	// Page is the page's title; Heading the section's, empty for the
	// introduction.
	Page    string `json:"page"`
	Heading string `json:"heading,omitempty"`
	Text    string `json:"text"`
}

// Search returns the documentation in the locale cut into sections, for the
// search dialog to look through in the browser.
func (s *Site) Search(locale i18n.Locale) []Entry {
	var entries []Entry
	for _, page := range s.Pages(locale) {
		ids := slugger{}
		entry := Entry{URL: page.URL(), Page: page.Title, Text: page.Description}
		var text []string
		flush := func() {
			entry.Text = strings.TrimSpace(entry.Text + " " + strings.Join(strings.Fields(strings.Join(text, " ")), " "))
			entries = append(entries, entry)
			text = nil
		}
		forEachLine(body(page.Body, Origin), func(line string, fenced bool) {
			if fenced {
				if !fence.MatchString(line) {
					text = append(text, line)
				}
				return
			}
			if depth, title := heading(line); depth == 2 || depth == 3 {
				flush()
				entry = Entry{URL: page.URL() + "#" + ids.slug(title), Page: page.Title, Heading: title}
				return
			}
			text = append(text, searchText(line))
		})
		flush()
	}

	return entries
}

var (
	tableRule   = regexp.MustCompile(`^\|?[\s|:-]+\|?$`)
	linePrefix  = regexp.MustCompile(`^\s*(?:>\s?)*(?:[-*]\s|\d+\.\s)?`)
	boldOrTable = regexp.MustCompile(`\*\*|\|`)
)

func searchText(line string) string {
	if tableRule.MatchString(line) {
		return ""
	}
	line = linePrefix.ReplaceAllString(line, "")

	return boldOrTable.ReplaceAllString(plainText(line), " ")
}

// Index is llms.txt (https://llmstxt.org): what OpenLingQ is, then a link to
// the Markdown of every page, grouped like the sidebar.
func (s *Site) Index(origin string) string {
	var out strings.Builder
	fmt.Fprintf(&out, `# OpenLingQ

> OpenLingQ is an open-source (AGPL-3.0) alternative to LingQ: read and listen to content you like in the language you're learning, look up the words you don't know, and review them with spaced repetition. Anyone can run it on their own server.

- Every page of the documentation in one file: %[1]s/llms-full.txt
- MCP server for AI assistants (Streamable HTTP): %[1]s/mcp, with an API token from %[1]s/settings/tokens sent as `+"`Authorization: Bearer <token>`"+`
- Each documentation page is also Markdown: add `+"`.md`"+` to its URL (%[1]s/docs/index.md for the introduction).
- Source code: https://github.com/alexisbcz/openlingq
`, origin)

	var walk func(nodes []Node, depth int)
	walk = func(nodes []Node, depth int) {
		for _, node := range nodes {
			switch node.Type {
			case "separator":
				fmt.Fprintf(&out, "\n## %s\n\n", node.Title)
			case "folder":
				fmt.Fprintf(&out, "%s- %s\n", strings.Repeat("  ", depth), node.Title)
				walk(node.Children, depth+1)
			case "page":
				page, _ := s.Page(strings.TrimPrefix(strings.TrimPrefix(node.URL, "/docs"), "/"), i18n.Default)
				fmt.Fprintf(&out, "%s- [%s](%s%s)", strings.Repeat("  ", depth), page.Title, origin, page.MarkdownURL())
				if page.Description != "" {
					fmt.Fprintf(&out, ": %s", page.Description)
				}
				out.WriteString("\n")
			}
		}
	}
	walk(s.Tree(i18n.Default), 0)

	return out.String()
}

// Full is llms-full.txt: every page's Markdown, in sidebar order.
func (s *Site) Full(origin string) string {
	pages := s.Pages(i18n.Default)
	parts := make([]string, len(pages))
	for i, page := range pages {
		parts[i] = Markdown(page, origin)
	}

	return strings.Join(parts, "\n---\n\n")
}
