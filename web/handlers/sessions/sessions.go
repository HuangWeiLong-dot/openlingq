// Package sessions logs users in with their email and password, and out.
package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Email, rule.Required.Message(t.EmailRequired), rule.Email.Message(t.EmailInvalid)),
		rule.Field(&f.Password, rule.Required.Message(t.PasswordRequired)),
	), nil
}

// Create shows the sign-in page.
func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", nil)
}

// Store signs the user in. Only failed attempts count toward the limit of
// five a minute per email address and IP.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", i18n.T(r).TooManyAttempts))
		}

		return web.Fail(err)
	}

	// auth.Validate and auth.Login rather than auth.Attempt, so the
	// credentials error is in the visitor's language.
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", i18n.T(r).Credentials)
	}

	_ = rate.Clear(r, key)

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// Destroy signs the user out.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
