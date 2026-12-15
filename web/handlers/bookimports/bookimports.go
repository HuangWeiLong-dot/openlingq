// Package bookimports turns an EPUB book into a course, one lesson per chapter.
package bookimports

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/importers"
	"app/models"
	"app/support/languages"
)

const MaxUploadMB = 50

type NewBook struct {
	Language string      `json:"language"`
	Book     *web.Upload `json:"book"`
}

func (f *NewBook) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Language, rule.Required.Message(t.LanguageRequired), rule.In(languages.Codes()...).Message(t.LanguageRequired)),
		rule.Field(&f.Book,
			rule.Required.Message(t.BookRequired),
			rule.Extensions("epub").Message(t.BookInvalid),
			rule.Max(MaxUploadMB*1024).Message(t.BookInvalid),
		),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewBook]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.Book.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	book, err := importers.ReadEPUB(file, form.Book.Size)
	if errors.Is(err, importers.ErrNotEPUB) {
		return web.Invalid("book", i18n.T(r).BookInvalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	course, err := actions.ImportBook(r, models.CurrentUser(r), form.Language, book)
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.Created(course)
	}

	return web.RedirectRoute("courses.show", "course", &course)
}
