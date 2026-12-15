// Package apitokens manages the tokens that let AI assistants, through the MCP
// server, act on the user's behalf.
package apitokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/i18n"
	"app/models"
)

const prefix = "olq_"

type NewToken struct {
	Name string `json:"name"`
}

func (f *NewToken) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message(t.TokenNameRequired), rule.Max(255)),
	), nil
}

func Index(r *web.Request) *web.Response {
	tokens, err := model.Query[models.APIToken]().
		Scope(models.OwnedBy[models.APIToken](models.CurrentUser(r))).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Tokens", inertia.Props{
		"tokens":   tokens,
		"endpoint": urls.To(r, "/mcp"),
	})
}

// Store creates a token and shows it once; only its hash is kept.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	plain, err := Issue(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", plain)

	return web.RedirectRoute("tokens.index")
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.Query[models.APIToken]().Scope(models.OwnedBy[models.APIToken](models.CurrentUser(r))).FromRoute(r, "token")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tokens.index")
}

// Issue creates a token for the user and returns it; only its hash is kept,
// so this is the one time it can be read.
func Issue(ctx context.Context, user *models.User, name string) (string, error) {
	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	plain := prefix + hex.EncodeToString(secret)

	token := models.APIToken{UserID: user.ID, Name: strings.TrimSpace(name), TokenHash: hash(plain)}

	return plain, model.Create(ctx, &token)
}

// Revoke deletes the token a request was made with, which is how the apps
// sign out.
func Revoke(r *web.Request) error {
	_, err := model.Query[models.APIToken]().WhereEq("token_hash", hash(presented(r))).Delete(r)

	return err
}

// User is the request guard for API routes: it finds the user whose token is
// in the Authorization header.
func User(r *web.Request) (*models.User, error) {
	plain := presented(r)
	if !strings.HasPrefix(plain, prefix) {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().WhereEq("token_hash", hash(plain)).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if _, err := model.Query[models.APIToken]().WhereEq("id", token.ID).Update(r, db.Values{"last_used_at": date.Now(r)}); err != nil {
		return nil, err
	}

	user, err := model.Find[models.User](r, token.UserID)
	if err == nil && user.SuspendedAt != nil {
		return nil, nil
	}
	if err == nil {
		err = accounts.Seen(r, &user)
	}

	return auth.Found(&user, err)
}

// presented reads the token as Bearer, or as LingQ clients send it:
// Authorization: Token olq_...
func presented(r *web.Request) string {
	if plain := r.BearerToken(); plain != "" {
		return plain
	}
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Token") {
		return ""
	}

	return strings.TrimSpace(token)
}

func hash(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
