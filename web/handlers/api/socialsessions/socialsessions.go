// Package socialsessions signs the apps in with Google. The app opens
// /auth/google/redirect?app=1&challenge=… in a browser; after Google, the
// server sends the browser to openlingq://auth?code=…, and the app trades the
// code and the secret behind the challenge for an API token here. The code
// works once, for five minutes, and only with that secret, so another app
// that catches the openlingq:// link can't use it.
package socialsessions

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/sessions"
	"app/handlers/apitokens"
	"app/i18n"
	"app/models"
)

// AppURL is where the browser goes back to the app. It is fixed, so the
// sign-in can't be turned into a redirect to anywhere else.
const AppURL = "openlingq://auth"

const sessionKey = "app_sign_in"

// Start is what the app asked for when it opened the browser.
type Start struct {
	Challenge  string `json:"challenge"`
	DeviceName string `json:"device_name"`
}

type grant struct {
	UserID     int64  `json:"user_id"`
	Challenge  string `json:"challenge"`
	DeviceName string `json:"device_name"`
}

// Begin remembers, for the Google callback, that an app started this
// sign-in. It reports false for an ordinary browser sign-in.
func Begin(r *web.Request) bool {
	query := r.URL.Query()
	if query.Get("app") == "" {
		return false
	}
	name := strings.TrimSpace(query.Get("device_name"))
	if len(name) > 100 {
		name = name[:100]
	}
	r.Session().Put(sessionKey, Start{Challenge: query.Get("challenge"), DeviceName: name})

	return true
}

// Pending returns the app sign-in this browser started, and forgets it.
func Pending(r *web.Request) (Start, bool) {
	return r.Session().Pull[Start](sessionKey)
}

// Finish sends the browser back to the app with a one-time code for user.
func Finish(r *web.Request, start Start, user *models.User) *web.Response {
	if start.Challenge == "" {
		return Fail(i18n.T(r).AppSignInFailed)
	}
	secret := make([]byte, 24)
	if _, err := rand.Read(secret); err != nil {
		return web.Fail(err)
	}
	code := hex.EncodeToString(secret)
	g := grant{UserID: user.ID, Challenge: start.Challenge, DeviceName: start.DeviceName}
	if err := cache.Put(r, key(code), g, 5*time.Minute); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(AppURL + "?" + url.Values{"code": {code}}.Encode())
}

// Fail sends the browser back to the app with a message to show.
func Fail(message string) *web.Response {
	return web.Redirect(AppURL + "?" + url.Values{"error": {message}}.Encode())
}

type Exchange struct {
	Code     string `json:"code"`
	Verifier string `json:"verifier"`
}

func (f *Exchange) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.Verifier, rule.Required),
	), nil
}

// Store trades a code from Finish for an API token.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Exchange]()
	if err != nil {
		return web.Fail(err)
	}
	t := i18n.T(r)

	g, ok, err := cache.Pull[grant](r, key(form.Code))
	if err != nil {
		return web.Fail(err)
	}
	if !ok || !verifies(form.Verifier, g.Challenge) {
		return web.Invalid("code", t.AppSignInFailed)
	}

	user, err := model.Query[models.User]().WhereEq("id", g.UserID).First(r)
	if err != nil {
		return web.Invalid("code", t.AppSignInFailed)
	}
	if user.SuspendedAt != nil {
		return web.Invalid("code", t.AccountSuspended)
	}

	name := g.DeviceName
	if name == "" {
		name = "OpenLingQ app"
	}
	token, err := apitokens.Issue(r, &user, name)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(sessions.Session{Token: token, User: &user})
}

func key(code string) string {
	sum := sha256.Sum256([]byte(code))

	return "app-sign-in:" + hex.EncodeToString(sum[:])
}

// verifies checks the challenge is the unpadded base64url SHA-256 of the
// verifier, as in OAuth's PKCE (S256).
func verifies(verifier, challenge string) bool {
	sum := sha256.Sum256([]byte(verifier))
	want := base64.RawURLEncoding.EncodeToString(sum[:])

	return subtle.ConstantTimeCompare([]byte(want), []byte(challenge)) == 1
}
