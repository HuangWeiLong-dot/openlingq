package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLocaleFollowsTheBrowserOnAFirstVisit(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertProp("locale", "en")
	client.WithHeader("Accept-Language", "fr-FR,fr;q=0.9,en;q=0.8").Get("/login").
		AssertProp("locale", "fr").
		AssertSee(`lang="fr"`)
}

func TestVisitorsCanChooseTheirLanguage(t *testing.T) {
	client := tests.New(t)

	client.Post("/locale", url.Values{"locale": {"es"}}).AssertCookie("locale", "es")

	// The choice wins over the browser's language.
	client.WithHeader("Accept-Language", "fr").Get("/login").AssertProp("locale", "es")
}

func TestOnlySupportedLanguagesCanBeChosen(t *testing.T) {
	client := tests.New(t)

	client.Post("/locale", url.Values{"locale": {"de"}}).AssertInvalid("locale")
}

func TestServerMessagesAreInTheVisitorsLanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithCookie("locale", "fr").
		Post("/register", url.Values{"email": {"pas-un-email"}, "password": {"court"}}).
		AssertInvalidMessage("name", "Veuillez saisir votre nom.").
		AssertInvalidMessage("email", "Veuillez saisir une adresse électronique valide.").
		AssertInvalidMessage("password", "au moins 8 caractères")

	client.WithCookie("locale", "es").
		Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalidMessage("email", "no coinciden con ninguna cuenta")
}
