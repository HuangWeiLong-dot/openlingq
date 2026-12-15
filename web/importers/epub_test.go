package importers

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func testEPUB(t *testing.T, chapters ...string) *bytes.Reader {
	t.Helper()

	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(content))
	}

	write("mimetype", "application/epub+zip")
	write("META-INF/container.xml", `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)

	var manifest, spine strings.Builder
	for i, chapter := range chapters {
		fmt.Fprintf(&manifest, `<item id="c%d" href="c%d.xhtml" media-type="application/xhtml+xml"/>`, i, i)
		fmt.Fprintf(&spine, `<itemref idref="c%d"/>`, i)
		write(fmt.Sprintf("OEBPS/c%d.xhtml", i), chapter)
	}
	write("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>El principito</dc:title></metadata><manifest>`+manifest.String()+`</manifest><spine>`+spine.String()+`</spine></package>`)

	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	return bytes.NewReader(buf.Bytes())
}

func TestEPUBChapterTitlesComeFromTheirTitleThenHeading(t *testing.T) {
	book := testEPUB(t,
		`<html><head><title>Dedicatoria</title></head><body><h2>A Léon Werth</h2><p>Pido perdón a los niños.</p></body></html>`,
		`<html><head><title>El principito</title></head><body><h2>Capítulo I</h2><p>Cuando yo tenía seis años.</p></body></html>`,
		`<html><head><title> </title></head><body><h3>Capítulo II</h3><p>Viví así, solo.</p></body></html>`,
		`<html><body><p>Sin título.</p></body></html>`,
	)

	got, err := ReadEPUB(book, book.Size())
	if err != nil {
		t.Fatal(err)
	}

	var titles []string
	for _, chapter := range got.Chapters {
		titles = append(titles, chapter.Title)
	}
	if want := "Dedicatoria|Capítulo I|Capítulo II|Chapter 4"; strings.Join(titles, "|") != want {
		t.Errorf("titles = %q, want %q", titles, want)
	}
}
