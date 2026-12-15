package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPeopleWhoSignedUpWithGoogleCanSetAPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = nil })

	client.ActingAs(&user).Get("/settings/password").
		AssertOK().
		AssertInertia("Settings/Password").
		AssertProp("has_password", false)
	client.ActingAs(&user).Put("/settings/password", url.Values{"password": {"a new secret"}}).
		AssertRedirect("/settings/password")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"a new secret"}}).
		AssertRedirect("/dashboard")
}

func TestChangingAPasswordNeedsTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password": {"wrong"},
		"password":         {"a new secret"},
	}).AssertInvalid("current_password")
	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password": {"password"},
		"password":         {"a new secret"},
	}).AssertRedirect("/settings/password")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"a new secret"}}).
		AssertRedirect("/dashboard")
}

func TestPasswordsNeedEightCharacters(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = nil })

	client.ActingAs(&user).Put("/settings/password", url.Values{"password": {"short"}}).
		AssertInvalid("password")
}
