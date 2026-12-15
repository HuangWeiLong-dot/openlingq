// Package docs reads the documentation in resources/docs: MDX pages, with a
// meta.json per folder for the sidebar's order, in every interface language.
//
// The browser renders the MDX itself (compiled by Vite, see
// resources/js/pages/Docs/Show.tsx); the server owns everything else: which
// pages exist, their titles, the sidebar, each page's headings, the search
// index, and the Markdown served to AI agents (llms.txt and /docs/<page>.md).
//
// A page's translations sit next to it: quickstart.fr.mdx is the French
// quickstart, meta.es.json the Spanish sidebar. A page with no translation
// falls back to English. Pages keep their MDX simple (see markdown.go) so the
// Markdown can be read from them without a JavaScript runtime.
package docs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"app/i18n"
)

// Page is one documentation page in one language.
type Page struct {
	// Slug is the page's path below /docs: "" for the introduction,
	// "reading" for reading/index.mdx, "reading/word-statuses".
	Slug string
	// File is the MDX file, relative to resources/docs.
	File        string
	Locale      i18n.Locale
	Title       string
	Description string
	Icon        string
	// Body is the MDX without its frontmatter.
	Body string
	TOC  []Heading
}

// URL is the page's address on the site.
func (p *Page) URL() string {
	if p.Slug == "" {
		return "/docs"
	}

	return "/docs/" + p.Slug
}

// MarkdownURL is the address of the page's Markdown, for AI agents.
func (p *Page) MarkdownURL() string {
	if p.Slug == "" {
		return "/docs/index.md"
	}

	return p.URL() + ".md"
}

// Heading is an entry in a page's table of contents.
type Heading struct {
	Depth int    `json:"depth"`
	Text  string `json:"text"`
	ID    string `json:"id"`
}

// Node is an item of the sidebar: a page, a folder of pages, or a separator
// with the name of the group of items below it.
type Node struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	URL   string `json:"url,omitempty"`
	Icon  string `json:"icon,omitempty"`
	// Overview marks a folder's own index page.
	Overview bool   `json:"overview,omitzero"`
	Children []Node `json:"children,omitempty"`
}

// Site is the whole documentation, parsed.
type Site struct {
	pages map[string]map[i18n.Locale]*Page
	trees map[i18n.Locale][]Node
	// titles names the documentation in each locale (the root meta.json).
	titles map[i18n.Locale]string
	// order lists every slug in sidebar order.
	order []string
}

// Page returns the page at slug in the locale, else in English.
func (s *Site) Page(slug string, locale i18n.Locale) (*Page, bool) {
	versions, ok := s.pages[slug]
	if !ok {
		return nil, false
	}
	if page, ok := versions[locale]; ok {
		return page, true
	}

	return versions[i18n.Default], true
}

// Title is the documentation's name in the locale.
func (s *Site) Title(locale i18n.Locale) string {
	return s.titles[locale]
}

// Tree returns the sidebar in the locale.
func (s *Site) Tree(locale i18n.Locale) []Node {
	return s.trees[locale]
}

// Pages returns every page in sidebar order, each in the locale or English.
func (s *Site) Pages(locale i18n.Locale) []*Page {
	pages := make([]*Page, 0, len(s.order))
	for _, slug := range s.order {
		page, _ := s.Page(slug, locale)
		pages = append(pages, page)
	}

	return pages
}

// Neighbours returns the pages before and after slug in the sidebar, or nil
// at either end.
func (s *Site) Neighbours(slug string, locale i18n.Locale) (prev, next *Page) {
	i := slices.Index(s.order, slug)
	if i > 0 {
		prev, _ = s.Page(s.order[i-1], locale)
	}
	if i >= 0 && i < len(s.order)-1 {
		next, _ = s.Page(s.order[i+1], locale)
	}

	return prev, next
}

// Library loads the Site from its files: once, or on every call when live,
// so pages edited during development show up without a restart.
type Library struct {
	fsys fs.FS
	live bool
	once sync.Once
	site *Site
	err  error
}

func NewLibrary(fsys fs.FS, live bool) *Library {
	return &Library{fsys: fsys, live: live}
}

func (l *Library) Site() (*Site, error) {
	if l.live {
		return Load(l.fsys)
	}
	l.once.Do(func() { l.site, l.err = Load(l.fsys) })

	return l.site, l.err
}

// Load parses every page and meta.json in fsys.
func Load(fsys fs.FS) (*Site, error) {
	site := &Site{pages: map[string]map[i18n.Locale]*Page{}, trees: map[i18n.Locale][]Node{}, titles: map[i18n.Locale]string{}}

	err := fs.WalkDir(fsys, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(file) != ".mdx" {
			return err
		}
		page, err := readPage(fsys, file)
		if err != nil {
			return fmt.Errorf("docs: %s: %w", file, err)
		}
		if site.pages[page.Slug] == nil {
			site.pages[page.Slug] = map[i18n.Locale]*Page{}
		}
		site.pages[page.Slug][page.Locale] = page

		return nil
	})
	if err != nil {
		return nil, err
	}
	for slug, versions := range site.pages {
		if versions[i18n.Default] == nil {
			return nil, fmt.Errorf("docs: %q has no English page", slug)
		}
	}

	for _, locale := range i18n.Locales {
		tree, err := site.folder(fsys, ".", locale)
		if err != nil {
			return nil, err
		}
		site.trees[locale] = tree
		meta, err := readMeta(fsys, ".", locale)
		if err != nil {
			return nil, err
		}
		site.titles[locale] = cmpOr(meta.Title, "Documentation")
	}
	site.order = slugs(site.trees[i18n.Default])

	return site, nil
}

// fileName splits "reading/index.fr.mdx" into its slug, "reading", and its
// locale.
func fileName(file string) (slug string, locale i18n.Locale) {
	name := strings.TrimSuffix(file, ".mdx")
	locale = i18n.Default
	if base, code, ok := cutLast(name, "."); ok {
		if l, ok := i18n.Parse(code); ok {
			name, locale = base, l
		}
	}
	if name == "index" {
		return "", locale
	}

	return strings.TrimSuffix(name, "/index"), locale
}

func cutLast(s, sep string) (before, after string, found bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}

	return s, "", false
}

func readPage(fsys fs.FS, file string) (*Page, error) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, err
	}
	meta, body, err := frontmatter(string(data))
	if err != nil {
		return nil, err
	}
	if meta["title"] == "" {
		return nil, errors.New("the frontmatter has no title")
	}
	slug, locale := fileName(file)

	return &Page{
		Slug:        slug,
		File:        file,
		Locale:      locale,
		Title:       meta["title"],
		Description: meta["description"],
		Icon:        meta["icon"],
		Body:        body,
		TOC:         toc(body),
	}, nil
}

// frontmatter splits a page into the "key: value" lines between its leading
// "---" fences and the rest.
func frontmatter(source string) (map[string]string, string, error) {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	rest, ok := strings.CutPrefix(source, "---\n")
	if !ok {
		return nil, "", errors.New("the page has no frontmatter")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", errors.New("the frontmatter is not closed")
	}
	meta := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		meta[strings.TrimSpace(key)] = value
	}

	return meta, strings.TrimLeft(body, "\n"), nil
}

type folderMeta struct {
	Title string   `json:"title"`
	Icon  string   `json:"icon"`
	Pages []string `json:"pages"`
}

func readMeta(fsys fs.FS, dir string, locale i18n.Locale) (folderMeta, error) {
	var meta folderMeta
	data, err := fs.ReadFile(fsys, path.Join(dir, "meta."+string(locale)+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		data, err = fs.ReadFile(fsys, path.Join(dir, "meta.json"))
	}
	if errors.Is(err, fs.ErrNotExist) {
		return meta, nil
	}
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return meta, fmt.Errorf("docs: %s/meta.json: %w", dir, err)
	}

	return meta, nil
}

var separator = regexp.MustCompile(`^---(.+)---$`)

// folder builds the sidebar items of a directory: the pages and folders its
// meta.json lists, in order, then the others alphabetically.
func (s *Site) folder(fsys fs.FS, dir string, locale i18n.Locale) ([]Node, error) {
	meta, err := readMeta(fsys, dir, locale)
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			names = append(names, name)
		} else if slug, l := fileName(name); path.Ext(name) == ".mdx" && l == i18n.Default {
			names = append(names, cmpOr(slug, "index"))
		}
	}
	order := slices.Clone(meta.Pages)
	for _, name := range names {
		if !slices.Contains(order, name) {
			order = append(order, name)
		}
	}

	var nodes []Node
	for _, name := range order {
		if m := separator.FindStringSubmatch(name); m != nil {
			nodes = append(nodes, Node{Type: "separator", Title: m[1]})
			continue
		}
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("docs: %s/meta.json lists %q, which does not exist", dir, name)
		}
		slug := path.Join(dir, name)
		if info, err := fs.Stat(fsys, slug); err == nil && info.IsDir() {
			node, err := s.subfolder(fsys, slug, locale)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, node)
			continue
		}
		if dir == "." && name == "index" {
			slug = ""
		} else if name == "index" {
			slug = dir
		}
		page, _ := s.Page(slug, locale)
		english, _ := s.Page(slug, i18n.Default)
		nodes = append(nodes, Node{Type: "page", Title: page.Title, URL: page.URL(), Icon: english.Icon, Overview: name == "index" && dir != "."})
	}

	return nodes, nil
}

func (s *Site) subfolder(fsys fs.FS, dir string, locale i18n.Locale) (Node, error) {
	meta, err := readMeta(fsys, dir, locale)
	if err != nil {
		return Node{}, err
	}
	// Icons come from the English files, so translations needn't repeat them.
	english, err := readMeta(fsys, dir, i18n.Default)
	if err != nil {
		return Node{}, err
	}
	children, err := s.folder(fsys, dir, locale)
	if err != nil {
		return Node{}, err
	}
	node := Node{Type: "folder", Title: cmpOr(meta.Title, path.Base(dir)), Icon: english.Icon, Children: children}
	if index, ok := s.Page(dir, i18n.Default); ok {
		node.URL = index.URL()
		node.Icon = cmpOr(node.Icon, index.Icon)
	}

	return node, nil
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

// slugs lists the pages of a sidebar in order.
func slugs(nodes []Node) []string {
	var out []string
	for _, node := range nodes {
		switch node.Type {
		case "page":
			out = append(out, strings.TrimPrefix(strings.TrimPrefix(node.URL, "/docs"), "/"))
		case "folder":
			out = append(out, slugs(node.Children)...)
		}
	}

	return out
}

// toc lists a page's ## and ### headings, with the ids the browser gives
// them (resources/js/components/docs/mdx-plugins.ts uses the same rules).
func toc(body string) []Heading {
	var headings []Heading
	ids := slugger{}
	forEachLine(body, func(line string, fenced bool) {
		if fenced {
			return
		}
		depth, text := heading(line)
		if depth == 2 || depth == 3 {
			headings = append(headings, Heading{Depth: depth, Text: text, ID: ids.slug(text)})
		}
	})

	return headings
}

// heading returns the depth and plain text of a Markdown heading line, or 0.
func heading(line string) (int, string) {
	depth := 0
	for depth < len(line) && line[depth] == '#' {
		depth++
	}
	if depth == 0 || depth > 6 || len(line) == depth || line[depth] != ' ' {
		return 0, ""
	}

	return depth, plainText(strings.TrimSpace(line[depth:]))
}

var (
	markdownLink   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	inlineCode     = regexp.MustCompile("`([^`]*)`")
	emphasis       = regexp.MustCompile(`\*{1,2}([^*]+)\*{1,2}`)
	kbd            = regexp.MustCompile(`<Kbd>([^<]*)</Kbd>`)
	separatorRunes = func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }
)

// plainText drops the Markdown of a line: links and code keep their text,
// emphasis marks go.
func plainText(s string) string {
	s = kbd.ReplaceAllString(s, "$1")
	s = markdownLink.ReplaceAllString(s, "$1")
	s = inlineCode.ReplaceAllString(s, "$1")

	return emphasis.ReplaceAllString(s, "$1")
}

// slugger makes heading ids: lowercase, each run of characters other than
// letters and digits replaced by "-", and "-1", "-2"… on repeats.
type slugger map[string]int

func (seen slugger) slug(text string) string {
	id := strings.Join(strings.FieldsFunc(strings.ToLower(text), separatorRunes), "-")
	n := seen[id]
	seen[id]++
	if n > 0 {
		return fmt.Sprintf("%s-%d", id, n)
	}

	return id
}

var fence = regexp.MustCompile("^\\s*(```|~~~)")

// forEachLine calls fn with every line, and whether it sits inside a fenced
// code block (fence lines included).
func forEachLine(body string, fn func(line string, fenced bool)) {
	fenced := false
	for line := range strings.SplitSeq(body, "\n") {
		if fence.MatchString(line) {
			fenced = !fenced
			fn(line, true)
			continue
		}
		fn(line, fenced)
	}
}
