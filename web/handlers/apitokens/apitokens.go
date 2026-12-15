// Package apitokens manages the tokens that let AI assistants, through the MCP
// server, act on the user's behalf.
package apitokens

import (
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

	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil {
		return web.Fail(err)
	}
	plain := prefix + hex.EncodeToString(secret)

	token := models.APIToken{UserID: models.CurrentUser(r).ID, Name: strings.TrimSpace(form.Name), TokenHash: hash(plain)}
	if err := model.Create(r, &token); err != nil {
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

// User is the request guard for API routes: it finds the user whose token is
// in the Authorization: Bearer header.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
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

	return auth.Found(&user, err)
}

func hash(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
