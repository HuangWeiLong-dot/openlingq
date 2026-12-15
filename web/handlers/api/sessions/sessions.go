// Package sessions signs the apps in with an email and password, giving them
// an API token, and out again by revoking it.
package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/i18n"
	"app/models"
)

type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Login) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Email, rule.Required.Message(t.EmailRequired), rule.Email.Message(t.EmailInvalid)),
		rule.Field(&f.Password, rule.Required.Message(t.PasswordRequired)),
		rule.Field(&f.DeviceName, rule.Max(100)),
	), nil
}

type Session struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

// Store signs in with the same limit as the web: five failed attempts a
// minute per email address and IP.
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

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", i18n.T(r).Credentials)
	}
	if user.SuspendedAt != nil {
		return web.Invalid("email", i18n.T(r).AccountSuspended)
	}

	_ = rate.Clear(r, key)

	name := strings.TrimSpace(form.DeviceName)
	if name == "" {
		name = "OpenLingQ app"
	}
	token, err := apitokens.Issue(r, user, name)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(Session{Token: token, User: user})
}

func Destroy(r *web.Request) *web.Response {
	if err := apitokens.Revoke(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
