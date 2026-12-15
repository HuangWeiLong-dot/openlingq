package reading

import (
	"cmp"
	"io"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Document is the readable text of an HTML page.
type Document struct {
	// Title is the first heading, or the <title> when there is none.
	Title string
	// Heading is the first h1, h2 or h3.
	Heading string
	// HeadTitle is the <title>.
	HeadTitle  string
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
// first heading and the <title>. Ruby annotations
// (furigana) are skipped so Japanese reads as written.
func ParseHTML(r io.Reader) (Document, error) {
	root, err := html.Parse(r)
	if err != nil {
		return Document{}, err
	}

	doc := Document{HeadTitle: collapseSpaces(textOf(find(root, atom.Title)))}
	var current strings.Builder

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
			if skipped[n.DataAtom] || n.DataAtom == atom.Title {
				return
			}
			if isHeading(n.DataAtom) && doc.Heading == "" {
				doc.Heading = collapseSpaces(textOf(n))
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

	doc.Title = cmp.Or(doc.Heading, doc.HeadTitle)

	return doc, nil
}

// find returns the first element of type a, or nil. It looks inside skipped
// elements too, since <title> lives in <head>.
func find(n *html.Node, a atom.Atom) *html.Node {
	if n.Type == html.ElementNode && n.DataAtom == a {
		return n
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if found := find(child, a); found != nil {
			return found
		}
	}

	return nil
}

func isHeading(a atom.Atom) bool {
	return a == atom.H1 || a == atom.H2 || a == atom.H3
}

func textOf(n *html.Node) string {
	if n == nil {
		return ""
	}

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
