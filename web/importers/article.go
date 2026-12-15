package importers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"

	"codeberg.org/readeck/go-readability/v2"
	"go.laravel.com/httpclient"

	"app/reading"
)

// UserAgent identifies openlingq to the sites and APIs it reads.
const UserAgent = "openlingq/1.0 (+https://github.com/alexisbcz/openlingq)"

var ErrPrivateAddress = errors.New("that address isn't on the public internet")

// FetchArticle downloads a web page and keeps only its article: the title and
// the paragraphs of the main text, without menus, ads or comments.
func FetchArticle(ctx context.Context, rawURL string) (reading.Document, error) {
	page, err := PublicURL(rawURL)
	if err != nil {
		return reading.Document{}, err
	}

	res, err := httpclient.EnsureSuccessful().
		Header("User-Agent", UserAgent).
		Accept("text/html,application/xhtml+xml").
		Get(ctx, page.String())
	if err != nil {
		return reading.Document{}, fmt.Errorf("fetching %s: %w", page.Host, err)
	}

	article, err := readability.FromReader(bytes.NewReader(res.Body), page)
	if err != nil {
		return reading.Document{}, fmt.Errorf("reading %s: %w", page.Host, err)
	}

	var content bytes.Buffer
	if err := article.RenderHTML(&content); err != nil {
		return reading.Document{}, err
	}

	doc, err := reading.ParseHTML(&content)
	if err != nil {
		return reading.Document{}, err
	}
	if len(doc.Paragraphs) > 0 && doc.Title != "" && doc.Paragraphs[0] == doc.Title {
		doc.Paragraphs = doc.Paragraphs[1:]
	}
	if title := strings.TrimSpace(article.Title()); title != "" {
		doc.Title = title
	}
	if len(doc.Paragraphs) == 0 {
		return reading.Document{}, fmt.Errorf("no article text found on %s", page.Host)
	}

	return doc, nil
}

// PublicURL refuses anything but http(s) URLs to public hosts, so imports
// can't be used to read the server's own network...
func PublicURL(rawURL string) (*url.URL, error) {
	page, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (page.Scheme != "http" && page.Scheme != "https") || page.Hostname() == "" {
		return nil, fmt.Errorf("%q isn't a web address", rawURL)
	}

	host := strings.ToLower(page.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".internal") {
		return nil, ErrPrivateAddress
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return nil, ErrPrivateAddress
		}
	}

	return page, nil
}
