package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/handlers/discordaccounts"
	"app/models"
	"app/tests"
)

func discordProfile() *social.Profile {
	return &social.Profile{ID: "discord-123", Name: "Ada", Nickname: "ada.lovelace"}
}

func TestPeopleCanConnectTheirDiscordAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	discord := client.ActingAs(&user).FakeSocial(discordaccounts.Provider, discordProfile())

	discord.Get("/settings/discord/connect").AssertRedirect("https://social.fake/discord/authorize")
	discord.Get(discordaccounts.Callback).AssertRedirect("/settings/discord")

	client.AssertDatabaseHas("users", db.Values{
		"id":               user.ID,
		"discord_id":       "discord-123",
		"discord_username": "ada.lovelace",
	})
}

func TestADiscordAccountLinksToOnlyOneUser(t *testing.T) {
	client := tests.New(t)
	id := "discord-123"
	client.Create(factories.User, func(u *models.User) { u.DiscordID = &id })
	user := client.Create(factories.User)

	client.ActingAs(&user).FakeSocial(discordaccounts.Provider, discordProfile()).
		Get(discordaccounts.Callback).
		AssertRedirect("/settings/discord")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "discord_id": nil})
}

func TestPeopleCanDisconnectTheirDiscordAccount(t *testing.T) {
	client := tests.New(t)
	id, name := "discord-123", "ada.lovelace"
	user := client.Create(factories.User, func(u *models.User) {
		u.DiscordID = &id
		u.DiscordUsername = &name
	})

	client.ActingAs(&user).Get("/settings/discord").
		AssertOK().
		AssertInertia("Settings/Discord").
		AssertProp("auth.user.discord_username", "ada.lovelace")
	client.ActingAs(&user).Delete("/settings/discord").AssertRedirect("/settings/discord")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "discord_id": nil, "discord_username": nil})
}

func TestCancellingOnDiscordLinksNothing(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).FakeSocialDenied(discordaccounts.Provider).
		Get(discordaccounts.Callback).
		AssertRedirect("/settings/discord")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "discord_id": nil})
}

func TestDiscordIsNotAWayToSignIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/auth/discord/redirect").AssertNotFound()
	client.FakeSocial(discordaccounts.Provider, discordProfile()).Get("/auth/discord/callback").AssertNotFound()
	client.Get("/settings/discord/connect").AssertRedirect("/login")
}

func TestTheDiscordSettingsShowOnlyWhenConfigured(t *testing.T) {
	off := tests.New(t, laraveltest.Env(map[string]string{"DISCORD_CLIENT_ID": "", "DISCORD_CLIENT_SECRET": ""}))
	user := off.Create(factories.User)
	off.ActingAs(&user).Get("/dashboard").AssertProp("discord.enabled", false)

	on := tests.New(t, laraveltest.Env(map[string]string{"DISCORD_CLIENT_ID": "id", "DISCORD_CLIENT_SECRET": "secret"}))
	other := on.Create(factories.User)
	on.ActingAs(&other).Get("/dashboard").AssertProp("discord.enabled", true)
}
