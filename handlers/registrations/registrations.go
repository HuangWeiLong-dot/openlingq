// Package registrations signs new users up with a name, email and password.
package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
	"app/services"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message(t.NameRequired),
			rule.Max(255).Message(t.NameTooLong),
		),
		rule.Field(&f.Email,
			rule.Required.Message(t.EmailRequired),
			rule.Email.Message(t.EmailInvalid),
			rule.Max(255).Message(t.EmailTooLong),
			model.Unique[models.User]().Message(t.EmailTaken),
		),
		rule.Field(&f.Password,
			rule.Required.Message(t.PasswordRequired),
			rule.Min(8).Message(t.PasswordTooShort),
			hash.Password.Message(t.PasswordTooLong),
		),
	), nil
}

// Create shows the sign-up page.
func Create(r *web.Request) *web.Response {
	if !services.From(r).Registration {
		return closed(r)
	}

	return inertia.Render("Auth/Register", nil)
}

// Store creates the account and signs the new user in.
func Store(r *web.Request) *web.Response {
	if !services.From(r).Registration {
		return closed(r)
	}

	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

// closed sends people to sign in when the install takes no new accounts.
func closed(r *web.Request) *web.Response {
	inertia.Flash(r, "error", i18n.T(r).RegistrationClosed)

	return web.RedirectRoute("login")
}
