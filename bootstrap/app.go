package bootstrap

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/billing"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/i18n"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/onboarding"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/languages"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Bare:     routes.Bare,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
			m.Web.Append(i18n.Middleware{})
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
