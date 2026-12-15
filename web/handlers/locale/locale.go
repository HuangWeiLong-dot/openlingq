// Package locale saves the visitor's interface language.
package locale

import (
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
)

type Choice struct {
	Locale string `json:"locale"`
}

func (f *Choice) Rules() validation.Rules {
	allowed := make([]string, len(i18n.Locales))
	for i, locale := range i18n.Locales {
		allowed[i] = string(locale)
	}

	return validation.For(f, rule.Field(&f.Locale, rule.Required, rule.In(allowed...)))
}

// Update remembers the language for a year and reloads the page in it.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().WithCookie(cookie.New(i18n.Cookie, form.Locale, 365*24*time.Hour))
}
