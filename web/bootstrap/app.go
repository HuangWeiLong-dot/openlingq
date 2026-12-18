package bootstrap

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/accounts"
	"app/actions"
	"app/billing"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/discordaccounts"
	"app/i18n"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/onboarding"
	"app/resources"
	"app/routes"
	"app/seo"
	"app/services"
	"app/support/languages"
)

// privateNetworks are trusted as proxies unless TRUSTED_PROXIES says
// otherwise: a proxy on the same machine, or on Docker's bridge network.
var privateNetworks = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

func Options() laravel.Options {
	// Configure sees the environment and Middleware doesn't, so the proxies
	// are read in one and set in the other.
	var proxies []string

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			proxies = trustedProxies(cfg, env)
		},
		Register: func(app *laravel.Registrar) error {
			app.SocialProvider(discordaccounts.Provider, social.OAuth2{
				AuthorizeURL: "https://discord.com/oauth2/authorize",
				TokenURL:     "https://discord.com/api/oauth2/token",
				Scopes:       []string{"identify"},
				ClientID:     app.Env().String("DISCORD_CLIENT_ID", ""),
				ClientSecret: app.Env().String("DISCORD_CLIENT_SECRET", ""),
				RedirectURI:  discordaccounts.Callback,
				User:         discordaccounts.User,
			})

			return nil
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Bare:     routes.Bare,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if proxies != nil {
				m.Proxies = proxies
			}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(accounts.Active{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
			m.Web.Append(i18n.Middleware{}, seo.Indexing{})
			m.Web.Append(socialVideo(cfg.App.URL))
		},
		Views: resources.Views,

		Head: head.Config{
			Defaults: head.Head{
				Description: "The open source alternative to LingQ.",
				Type:        "website",
				SiteName:    "OpenLingQ",
				TwitterCard: "summary_large_image",
				Images: []head.Image{{
					URL:    "/og.png",
					Alt:    "OpenLingQ: read what you love, learn every word.",
					Width:  1200,
					Height: 630,
				}},
			},
			Errors: func(int) head.Head { return seo.Private },
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// trustedProxies reads TRUSTED_PROXIES: addresses and networks, "*" for
// whichever proxy calls, or "none". Unset, it trusts private networks, except
// on Laravel Cloud, which trusts its own proxy.
func trustedProxies(cfg *config.Config, env *config.Env) []string {
	switch list := env.List("TRUSTED_PROXIES"); {
	case len(list) == 1 && list[0] == "none":
		return []string{}
	case len(list) > 0:
		return list
	case cfg.App.Cloud:
		return nil
	default:
		return privateNetworks
	}
}

func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)

	due := 0
	if user := models.CurrentUser(r); user != nil && user.Language() != "" {
		var err error
		if due, err = actions.DueCount(r, user, user.Language()); err != nil {
			return nil, err
		}
	}

	stripe := services.From(r).Stripe
	plan := map[string]any{"enabled": stripe.Enabled(), "paid": false}
	if user := models.CurrentUser(r); user != nil && stripe.Enabled() {
		sub, err := billing.For(r, user)
		if err != nil {
			return nil, err
		}
		plan["paid"] = sub.Paid()
	}
	if stripe.Enabled() {
		// Pages fall back to their built-in prices if Stripe can't be reached.
		if prices, err := billing.Prices(r); err != nil {
			slog.WarnContext(r, "Couldn't read the prices from Stripe.", "error", err)
		} else {
			plan["prices"] = prices
		}
	}

	props := inertia.Props{
		"billing":     plan,
		"languages":   languages.All,
		"reviews.due": due,
		"name":        cfg.App.Name,
		"locale":      i18n.FromRequest(r),
		"status":      r.Session().Get("status"),
		"auth.user":   models.CurrentUser(r),
		// Which social logins are configured, so pages only offer those.
		"auth.providers.google": cfg.Social.Google != nil && cfg.Social.Google.ClientID != "",
		// Whether people can link a Discord account in Settings.
		"discord.enabled": services.From(r).DiscordEnabled,
		// The on-device models pages may run, and their key.
		"desertant": services.From(r).Desertant,
		// The languages pages speak with Phonon on the device, and its files.
		"speech": services.From(r).Phonon.Offer(cfg.App.StoragePath()),
		// Whether to offer sign-up links at all.
		"auth.registration": services.From(r).Registration,
	}

	// Lazy, so the guide is read after the handler runs and skipped by
	// partial reloads that don't ask for it.
	if user := models.CurrentUser(r); user != nil && user.OnboardingDismissedAt == nil {
		props["onboarding"] = inertia.Lazy(func(ctx context.Context) (onboarding.Guide, error) {
			return onboarding.For(ctx, user)
		})
	}

	return props, nil
}

// socialVideo adds the og:video tags for public/og.mp4 (rendered by `npm run og`).
// Unlike images, head does not expand Meta values, so the URL is built here.
func socialVideo(appURL string) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		head.Merge(r, head.Head{Meta: map[string]string{
			"og:video":        appURL + "/og.mp4",
			"og:video:type":   "video/mp4",
			"og:video:width":  "1200",
			"og:video:height": "630",
		}})

		return next(r)
	}
}
