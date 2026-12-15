// Package discordaccounts links a Discord account to the signed-in user, so
// the community bot knows who is who. It never signs anyone in.
package discordaccounts

import (
	"context"
	"errors"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/i18n"
	"app/models"
)

// Provider is the social provider registered in bootstrap/app.go.
const Provider social.Provider = "discord"

// Callback is where Discord sends the user back. Register it in the Discord
// application's OAuth2 redirects.
const Callback = "/settings/discord/callback"

func Show(r *web.Request) *web.Response {
	return inertia.Render("Settings/Discord", nil)
}

// Create sends the user to Discord to approve the link.
func Create(r *web.Request) *web.Response {
	return social.Redirect(r, Provider)
}

// Store links the Discord account Discord sent back, unless it is already
// linked to someone else.
func Store(r *web.Request) *web.Response {
	t := i18n.T(r)
	profile, err := social.User(r, Provider)
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("discord.show")
	}
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	taken, err := model.Query[models.User]().
		WhereEq("discord_id", profile.ID).
		Where("id", "!=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		inertia.Flash(r, "toast", t.DiscordTaken)

		return web.RedirectRoute("discord.show")
	}

	username := profile.Nickname
	if err := link(r, user, &profile.ID, &username); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", t.DiscordConnected)

	return web.RedirectRoute("discord.show")
}

// Destroy unlinks the user's Discord account.
func Destroy(r *web.Request) *web.Response {
	if err := link(r, models.CurrentUser(r), nil, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", i18n.T(r).DiscordDisconnected)

	return web.RedirectRoute("discord.show")
}

func link(ctx context.Context, user *models.User, id, username *string) error {
	return model.Update(ctx, user, db.Values{"discord_id": id, "discord_username": username})
}

// User reads the Discord account from the API with the access token.
func User(ctx context.Context, token social.Token) (*social.Profile, error) {
	res, err := httpclient.Token(token.Access).
		EnsureSuccessful().
		Get(ctx, "https://discord.com/api/users/@me")
	if err != nil {
		return nil, err
	}

	type discordUser struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Name     string `json:"global_name"`
	}
	account, err := res.JSON[discordUser]()
	if err != nil {
		return nil, err
	}

	return &social.Profile{ID: account.ID, Name: account.Name, Nickname: account.Username}, nil
}
