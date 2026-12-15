// Package i18n picks the interface language for each request and holds the
// messages the server writes itself, such as validation errors.
//
// The language is a cookie (Cookie), set by the language switcher; a first
// visit gets the browser's Accept-Language, else English. URLs don't change
// with the language. The frontend's own messages live in
// resources/js/lib/i18n/dictionaries.
//
// To add a language: add it to Locales and dictionaries here, add
// messages_<code>.go, then mirror it in resources/js/lib/i18n/config.ts and
// add resources/js/lib/i18n/dictionaries/<code>.ts.
package i18n

import (
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Locale string

const (
	English Locale = "en"
	French  Locale = "fr"
	Spanish Locale = "es"
)

// Locales lists the supported interface languages, English first.
var Locales = []Locale{English, French, Spanish}

const (
	Default = English
	// Cookie names the cookie that remembers the visitor's choice.
	Cookie = "locale"
)

var dictionaries = map[Locale]*Messages{English: &en, French: &fr, Spanish: &es}

// Parse returns the supported locale named by value.
func Parse(value string) (Locale, bool) {
	locale := Locale(value)

	return locale, slices.Contains(Locales, locale)
}

// Negotiate returns the best supported locale for an Accept-Language header,
// matching on the primary language ("fr-CA" counts as "fr").
func Negotiate(header string) Locale {
	best, bestQ := Default, 0.0
	for part := range strings.SplitSeq(header, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			q = parsed
		}
		primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if locale, ok := Parse(primary); ok && q > bestQ {
			best, bestQ = locale, q
		}
	}

	return best
}

// FromRequest returns the visitor's language: their choice, else their
// browser's.
func FromRequest(r *web.Request) Locale {
	if c, err := r.Cookie(Cookie); err == nil {
		if locale, ok := Parse(c.Value); ok {
			return locale
		}
	}

	return Negotiate(r.Header.Get("Accept-Language"))
}

// T returns the server's messages in the visitor's language.
func T(r *web.Request) *Messages {
	return dictionaries[FromRequest(r)]
}

// Middleware gives the root view the visitor's language, for <html lang>.
// Append it to the web group after inertia.Middleware.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "locale", string(FromRequest(r)))

	return next(r)
}
