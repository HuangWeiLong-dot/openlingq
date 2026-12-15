package docs

import (
	"fmt"
	"regexp"
	"strings"
)

// Origin is the server's address as the pages write it; Markdown replaces it
// with the real one, as the browser does (resources/js/components/docs).
const Origin = "https://openlingq.example.com"

// The MDX components, each on lines of its own:
//
//	<Callout type="info|tip|warn|error" title="…">   a note
//	<Steps> <Step>                                    numbered steps, each with a ### heading
//	<Tabs> <Tab value="…">                            tabs
//	<Cards> <Card title="…" href="…" icon="…">        links to other pages
//	<Accordions> <Accordion title="…">                collapsible answers
//	<TypeTable> <Field name="…" type="…" default="…" required>  a reference table
//
// plus <Kbd>…</Kbd> inline. Props are plain strings, so the Markdown below can
// be read from the MDX without evaluating it.
var (
	blockTag  = regexp.MustCompile(`^\s*<(/?)(Callout|Steps|Step|Tabs|Tab|Cards|Card|Accordions|Accordion|TypeTable|Field)((?:\s+[a-zA-Z]+(?:="[^"]*")?)*)\s*>\s*$`)
	attribute = regexp.MustCompile(`([a-zA-Z]+)(?:="([^"]*)")?`)
	siteLink  = regexp.MustCompile(`\]\((/[^)\s]*)\)`)
)

var calloutLabels = map[string]string{"tip": "Tip", "warn": "Warning", "warning": "Warning", "error": "Important"}

func attributes(source string) map[string]string {
	attrs := map[string]string{}
	for _, m := range attribute.FindAllStringSubmatch(source, -1) {
		attrs[m[1]] = m[2]
		if !strings.Contains(m[0], "=") {
			attrs[m[1]] = "true"
		}
	}

	return attrs
}

// Markdown renders a page for AI agents: its title, description and address,
// then its body with each component written as plain Markdown, and links made
// absolute (to the Markdown of other pages).
func Markdown(page *Page, origin string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "# %s\n\n", page.Title)
	if page.Description != "" {
		fmt.Fprintf(&out, "> %s\n\n", page.Description)
	}
	fmt.Fprintf(&out, "Source: %s%s\n\n", origin, page.URL())
	out.WriteString(body(page.Body, origin))

	return strings.TrimRight(out.String(), "\n") + "\n"
}

// body converts MDX to Markdown, line by line.
func body(source, origin string) string {
	var (
		lines  []string
		quote  bool     // inside a Callout
		card   []string // the open Card: title, href, then its body
		field  []string // the open Field: name, type, default, required, then its body
		fields []string // the rows of the open TypeTable
	)
	emit := func(line string) {
		if quote {
			line = strings.TrimRight("> "+line, " ")
		}
		lines = append(lines, line)
	}

	forEachLine(source, func(line string, fenced bool) {
		line = strings.ReplaceAll(line, Origin, origin)
		if fenced {
			if card != nil || field != nil {
				return
			}
			emit(line)
			return
		}

		m := blockTag.FindStringSubmatch(line)
		if m == nil {
			line = inline(line, origin)
			switch {
			case field != nil:
				field = append(field, line)
			case card != nil:
				card = append(card, line)
			default:
				emit(line)
			}
			return
		}

		closing, name, attrs := m[1] == "/", m[2], attributes(m[3])
		switch {
		case name == "Callout" && !closing:
			label := calloutLabels[attrs["type"]]
			if label == "" {
				label = "Note"
			}
			emit("")
			quote = true
			if attrs["title"] != "" {
				emit(fmt.Sprintf("**%s: %s**", label, attrs["title"]))
			} else {
				emit(fmt.Sprintf("**%s**", label))
			}
		case name == "Callout":
			for len(lines) > 0 && (lines[len(lines)-1] == ">" || lines[len(lines)-1] == "") {
				lines = lines[:len(lines)-1]
			}
			quote = false
			emit("")
		case name == "Tab" && !closing:
			emit("")
			emit(fmt.Sprintf("**%s**", attrs["value"]))
		case name == "Accordion" && !closing:
			emit("")
			emit(fmt.Sprintf("**%s**", attrs["title"]))
		case name == "Card" && !closing:
			card = []string{attrs["title"], absolute(attrs["href"], origin)}
		case name == "Card":
			text := oneLine(card[2:])
			item := fmt.Sprintf("- [%s](%s)", card[0], card[1])
			if text != "" {
				item += ": " + text
			}
			emit(item)
			card = nil
		case name == "TypeTable" && !closing:
			fields = []string{}
		case name == "TypeTable":
			emit("")
			emit("| Name | Type | Default | Description |")
			emit("| --- | --- | --- | --- |")
			for _, row := range fields {
				emit(row)
			}
			emit("")
			fields = nil
		case name == "Field" && !closing:
			field = []string{attrs["name"], attrs["type"], attrs["default"], attrs["required"]}
		case name == "Field":
			nameCell := "`" + field[0] + "`"
			if field[3] == "true" {
				nameCell += " (required)"
			}
			cells := []string{nameCell, code(field[1]), code(field[2]), strings.ReplaceAll(oneLine(field[4:]), "|", `\|`)}
			fields = append(fields, "| "+strings.Join(cells, " | ")+" |")
			field = nil
		default:
			// Steps, Step, Tabs, Cards, Accordions and closing tags only
			// group their content.
			emit("")
		}
	})

	return collapseBlankLines(strings.Join(lines, "\n"))
}

func code(s string) string {
	if s == "" {
		return ""
	}

	return "`" + strings.ReplaceAll(s, "|", `\|`) + "`"
}

func oneLine(lines []string) string {
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
}

// inline writes <Kbd> as code, and makes the site's links absolute; links to
// documentation pages lead to their Markdown.
func inline(line, origin string) string {
	line = kbd.ReplaceAllString(line, "`$1`")

	return siteLink.ReplaceAllStringFunc(line, func(match string) string {
		return "](" + absolute(siteLink.FindStringSubmatch(match)[1], origin) + ")"
	})
}

// absolute returns the full address of a link on the site, or href itself
// when it leads elsewhere.
func absolute(href, origin string) string {
	if !strings.HasPrefix(href, "/") {
		return href
	}
	path, hash, _ := strings.Cut(href, "#")
	if path == "/docs" {
		path = "/docs/index.md"
	} else if strings.HasPrefix(path, "/docs/") {
		path += ".md"
	}
	if hash != "" {
		path += "#" + hash
	}

	return origin + path
}

var blankLines = regexp.MustCompile(`\n{3,}`)

func collapseBlankLines(s string) string {
	return strings.TrimSpace(blankLines.ReplaceAllString(s, "\n\n")) + "\n"
}
