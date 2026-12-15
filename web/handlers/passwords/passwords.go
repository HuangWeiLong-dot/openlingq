// Package passwords lets the signed-in user set or change their password.
// People who signed up with Google have none until they set one here, and
// the mobile apps sign in with a password.
package passwords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

type ChangePassword struct {
	Current  string `json:"current_password"`
	Password string `json:"password"`
}

func (f *ChangePassword) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Password,
			rule.Required.Message(t.PasswordRequired),
			rule.Min(8).Message(t.PasswordTooShort),
			hash.Password.Message(t.PasswordTooLong),
		),
	), nil
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Settings/Password", inertia.Props{
		"has_password": models.CurrentUser(r).Password != nil,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	t := i18n.T(r)
	user := models.CurrentUser(r)
	if user.Password != nil && !hash.Check(form.Current, *user.Password) {
		return web.Invalid("current_password", t.PasswordIncorrect)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", t.PasswordSaved)

	return web.RedirectRoute("password.show")
}
