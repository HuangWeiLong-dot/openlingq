// Package importers reads content from outside sources (books, web pages,
// videos and recordings) into paragraphs and timed cues.
package importers

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"app/reading"
)

var ErrNotEPUB = errors.New("not a valid EPUB file")

type Book struct {
	Title    string
	Author   string
	Chapters []Chapter
}

type Chapter struct {
	Title      string
	Paragraphs []string
}

// ReadEPUB reads a book's chapters in reading order, following the spine of
// its package document. Chapters without text, like cover pages, are skipped.
func ReadEPUB(r io.ReaderAt, size int64) (Book, error) {
	archive, err := zip.NewReader(r, size)
	if err != nil {
		return Book{}, ErrNotEPUB
	}

	rootfile, err := packagePath(archive)
	if err != nil {
		return Book{}, err
	}

	var pkg struct {
		Title    []string `xml:"metadata>title"`
		Creators []string `xml:"metadata>creator"`
		Items    []struct {
			ID   string `xml:"id,attr"`
			Href string `xml:"href,attr"`
		} `xml:"manifest>item"`
		Spine []struct {
			IDRef string `xml:"idref,attr"`
		} `xml:"spine>itemref"`
	}
	if err := decodeXML(archive, rootfile, &pkg); err != nil {
		return Book{}, err
	}

	hrefs := map[string]string{}
	for _, item := range pkg.Items {
		hrefs[item.ID] = item.Href
	}

	book := Book{Title: first(pkg.Title), Author: first(pkg.Creators)}
	for _, ref := range pkg.Spine {
		href, ok := hrefs[ref.IDRef]
		if !ok {
			continue
		}

		doc, err := readChapter(archive, path.Join(path.Dir(rootfile), href))
		if err != nil {
			return Book{}, err
		}
		if len(doc.Paragraphs) == 0 {
			continue
		}
		book.Chapters = append(book.Chapters, Chapter{
			Title:      chapterTitle(doc, book.Title, len(book.Chapters)+1),
			Paragraphs: doc.Paragraphs,
		})
	}

	if len(book.Chapters) == 0 {
		return Book{}, fmt.Errorf("%w: it has no readable chapters", ErrNotEPUB)
	}
	if book.Title == "" {
		book.Title = book.Chapters[0].Title
	}

	return book, nil
}

func packagePath(archive *zip.Reader) (string, error) {
	var container struct {
		Rootfiles []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := decodeXML(archive, "META-INF/container.xml", &container); err != nil || len(container.Rootfiles) == 0 {
		return "", ErrNotEPUB
	}

	return container.Rootfiles[0].Path, nil
}

func readChapter(archive *zip.Reader, name string) (reading.Document, error) {
	file, err := archive.Open(unescape(name))
	if err != nil {
		return reading.Document{}, nil
	}
	defer file.Close()

	doc, err := reading.ParseHTML(io.LimitReader(file, 32<<20))
	if err != nil {
		return reading.Document{}, fmt.Errorf("reading %s: %w", name, err)
	}

	return doc, nil
}

// chapterTitle prefers the chapter's <title>, unless the book just repeats
// its own title in every chapter, then the chapter's first heading.
func chapterTitle(doc reading.Document, bookTitle string, number int) string {
	switch {
	case doc.HeadTitle != "" && !strings.EqualFold(doc.HeadTitle, bookTitle):
		return doc.HeadTitle
	case doc.Heading != "":
		return doc.Heading
	default:
		return fmt.Sprintf("Chapter %d", number)
	}
}

func decodeXML(archive *zip.Reader, name string, v any) error {
	file, err := archive.Open(name)
	if err != nil {
		return fmt.Errorf("%w: missing %s", ErrNotEPUB, name)
	}
	defer file.Close()

	decoder := xml.NewDecoder(file)
	decoder.Strict = false
	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrNotEPUB, name, err)
	}

	return nil
}

func unescape(name string) string {
	return strings.ReplaceAll(name, "%20", " ")
}

func first(values []string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}

	return ""
}
