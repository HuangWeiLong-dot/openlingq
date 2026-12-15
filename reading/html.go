package reading

import (
	"io"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Document is the readable text of an HTML page.
type Document struct {
	Title      string
	Paragraphs []string
}

var blocks = map[atom.Atom]bool{
	atom.P: true, atom.Div: true, atom.Li: true, atom.Blockquote: true,
	atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Section: true, atom.Article: true, atom.Td: true, atom.Th: true, atom.Dd: true, atom.Dt: true,
	atom.Pre: true, atom.Figcaption: true, atom.Br: true, atom.Tr: true,
}

var skipped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Head: true,
	atom.Nav: true, atom.Rt: true, atom.Rp: true, atom.Svg: true, atom.Math: true,
}

// ParseHTML collects the text of each block element as a paragraph, and the
// first heading (or the <title>) as the document's title. Ruby annotations
// (furigana) are skipped so Japanese reads as written.
func ParseHTML(r io.Reader) (Document, error) {
	root, err := html.Parse(r)
	if err != nil {
		return Document{}, err
	}

	var doc Document
	var current strings.Builder
	var title string

	flush := func() {
		if text := collapseSpaces(current.String()); text != "" {
			doc.Paragraphs = append(doc.Paragraphs, text)
		}
		current.Reset()
	}

	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			current.WriteString(n.Data)
			return
		case html.ElementNode:
			if n.DataAtom == atom.Title && title == "" {
				title = collapseSpaces(textOf(n))
				return
			}
			if skipped[n.DataAtom] {
				return
			}
			if isHeading(n.DataAtom) && doc.Title == "" {
				doc.Title = collapseSpaces(textOf(n))
			}
		}

		block := n.Type == html.ElementNode && blocks[n.DataAtom]
		if block {
			flush()
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if block {
			flush()
		}
	}
	walk(root)
	flush()

	if doc.Title == "" {
		doc.Title = title
	}

	return doc, nil
}

func isHeading(a atom.Atom) bool {
	return a == atom.H1 || a == atom.H2 || a == atom.H3
}

func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		if n.Type == html.ElementNode && skipped[n.DataAtom] {
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)

	return b.String()
}
