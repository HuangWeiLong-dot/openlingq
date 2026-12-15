// Package studylanguages switches the language the signed-in user is studying.
package studylanguages

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
	"app/support/languages"
)

type ChooseLanguage struct {
	Language string `json:"language"`
}

func (f *ChooseLanguage) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Language,
			rule.Required.Message(t.LanguageRequired),
			rule.In(languages.Codes()...).Message(t.LanguageRequired),
		),
	), nil
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChooseLanguage]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{"study_language": form.Language}); err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() {
		user.StudyLanguage = &form.Language

		return web.JSON(user)
	}

	return web.Back()
}

// Chosen sends users who haven't picked a language yet to the dashboard,
// which asks them for one.
type Chosen struct{}

func (Chosen) Handle(r *web.Request, next web.Next) *web.Response {
	if user := models.CurrentUser(r); user != nil && user.StudyLanguage == nil {
		return web.RedirectRoute("dashboard")
	}

	return next(r)
}
