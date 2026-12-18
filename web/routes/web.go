package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/accounts"
	"app/handlers/adminoverview"
	"app/handlers/adminroles"
	"app/handlers/adminusers"
	"app/handlers/apitokens"
	"app/handlers/articleimports"
	"app/handlers/audioimports"
	"app/handlers/billingportal"
	"app/handlers/bookimports"
	"app/handlers/checkouts"
	"app/handlers/courses"
	"app/handlers/dailygoals"
	"app/handlers/dashboard"
	"app/handlers/discordaccounts"
	"app/handlers/docsearch"
	"app/handlers/docspages"
	"app/handlers/exports"
	"app/handlers/guidedanswers"
	"app/handlers/guidedattempts"
	"app/handlers/guidedcompletions"
	"app/handlers/guidedcourses"
	"app/handlers/guidedreadings"
	"app/handlers/learnpages"
	"app/handlers/lessonaudio"
	"app/handlers/lessoncompletions"
	"app/handlers/lessons"
	"app/handlers/llmsfull"
	"app/handlers/llmstxt"
	"app/handlers/locale"
	"app/handlers/lookups"
	"app/handlers/minedsentences"
	"app/handlers/onboardingdismissals"
	"app/handlers/passwords"
	"app/handlers/pricing"
	"app/handlers/registrations"
	"app/handlers/reviews"
	"app/handlers/robotstxt"
	"app/handlers/sessions"
	"app/handlers/sitemaps"
	"app/handlers/sociallogin"
	"app/handlers/speechbundles"
	"app/handlers/speechfiles"
	"app/handlers/studylanguages"
	"app/handlers/subscriptions"
	"app/handlers/suspensions"
	"app/handlers/terms"
	"app/handlers/videoimports"
	"app/handlers/welcome"
	"app/i18n"
	"app/seo"
)

func Web(route *routing.Router, cfg *config.Config) {
	// The public pages, in English here and in French and Spanish under /fr
	// and /es, so search engines index every language.
	route.Middleware(seo.Public{}).Group(func(route *routing.Router) {
		public(route, true)
	})
	for _, l := range i18n.Locales[1:] {
		route.Prefix(i18n.Prefix(l)).Middleware(i18n.Prefixed{Locale: l}, seo.Public{}).Group(func(route *routing.Router) {
			public(route, false)
		})
	}

	route.Post("/locale", locale.Update).Name("locale")
	route.Get("/robots.txt", robotstxt.Show)
	route.Get("/sitemap.xml", sitemaps.Show)
	route.Get("/llms.txt", llmstxt.Show).Name("llms")
	route.Get("/llms-full.txt", llmsfull.Show).Name("llms.full")
	// Phonon's models and voices, for the browser and the apps to speak with.
	route.Get("/speech/{language}/{file}", speechfiles.Show).Name("speech.files")
	// Their Core ML bundles, for iOS.
	route.Get("/speech/{language}/coreml/{path...}", speechbundles.Show).Name("speech.bundles")

	route.Middleware(auth.RedirectIfAuthenticated{}).WithHead(seo.Private).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)

		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).WithHead(seo.Private).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Put("/study-language", studylanguages.Update).Name("study-language.update")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Post("/onboarding/dismissal", onboardingdismissals.Store).Name("onboarding.dismissal.store")

		route.Middleware(studylanguages.Chosen{}).Group(func(route *routing.Router) {
			route.Get("/lessons", lessons.Index).Name("lessons.index")
			route.Get("/lessons/create", lessons.Create).Name("lessons.create")
			route.Get("/vocabulary", terms.Index).Name("terms.index")
			route.Get("/review", reviews.Index).Name("reviews.index")
		})

		route.Post("/lessons", lessons.Store).Name("lessons.store")
		route.Get("/lessons/{lesson}", lessons.Show).Name("lessons.show")
		route.Patch("/lessons/{lesson}", lessons.Update).Name("lessons.update")
		route.Delete("/lessons/{lesson}", lessons.Destroy).Name("lessons.destroy")
		route.Get("/lessons/{lesson}/audio", lessonaudio.Show).Name("lessons.audio")
		route.Post("/lessons/{lesson}/completion", lessoncompletions.Store).Name("lessons.completion.store")
		route.Delete("/lessons/{lesson}/completion", lessoncompletions.Destroy).Name("lessons.completion.destroy")

		route.Post("/imports/articles", articleimports.Store).Name("imports.articles")
		route.Post("/imports/videos", videoimports.Store).Name("imports.videos")
		route.Post("/imports/books", bookimports.Store).
			Name("imports.books").
			Limits(web.Limits{Uploads: (bookimports.MaxUploadMB + 1) << 20})
		route.Post("/imports/audio", audioimports.Store).
			Name("imports.audio").
			Limits(web.Limits{Uploads: (audioimports.MaxUploadMB + 1) << 20})

		route.Get("/courses/{course}", courses.Show).Name("courses.show")
		route.Delete("/courses/{course}", courses.Destroy).Name("courses.destroy")

		route.Post("/terms", terms.Store).Name("terms.store")
		route.Delete("/terms/{term}", terms.Destroy).Name("terms.destroy")
		route.Get("/lookup", lookups.Show).Name("lookup")

		route.Post("/reviews", reviews.Store).Name("reviews.store")

		route.Get("/guided", guidedcourses.Index).Name("guided.index")
		route.Get("/guided/courses/{course}", guidedcourses.Show).Name("guided.show")
		route.Post("/guided/attempts", guidedattempts.Store).Name("guided.attempts.store")
		route.Get("/guided/attempts/{attempt}", guidedattempts.Show).Name("guided.attempts.show")
		route.Post("/guided/attempts/{attempt}/answers", guidedanswers.Store).Name("guided.answers.store")
		route.Post("/guided/attempts/{attempt}/completion", guidedcompletions.Store).Name("guided.completion.store")
		route.Post("/guided/units/{unit}/reading", guidedreadings.Store).Name("guided.reading.store")
		route.Put("/guided/goal", dailygoals.Update).Name("guided.goal.update")

		route.Post("/sentences", minedsentences.Store).Name("sentences.store")
		route.Delete("/sentences/{sentence}", minedsentences.Destroy).Name("sentences.destroy")

		route.Get("/settings/password", passwords.Show).Name("password.show")
		route.Put("/settings/password", passwords.Update).Name("password.update")
		route.Get("/settings/export", exports.Index).Name("exports.index")
		route.Get("/exports/{format}", exports.Show).Name("exports.show")

		route.Get("/settings/tokens", apitokens.Index).Name("tokens.index")
		route.Post("/settings/tokens", apitokens.Store).Name("tokens.store")
		route.Delete("/settings/tokens/{token}", apitokens.Destroy).Name("tokens.destroy")

		route.Get("/settings/discord", discordaccounts.Show).Name("discord.show")
		route.Get("/settings/discord/connect", discordaccounts.Create).Name("discord.create")
		route.Get(discordaccounts.Callback, discordaccounts.Store).Name("discord.store")
		route.Delete("/settings/discord", discordaccounts.Destroy).Name("discord.destroy")

		route.Prefix("/admin").Middleware(accounts.Admins{}).Group(func(route *routing.Router) {
			route.Get("", adminoverview.Show).Name("admin.overview")
			route.Get("/users", adminusers.Index).Name("admin.users.index")
			route.Get("/users/{user}", adminusers.Show).Name("admin.users.show")
			route.Delete("/users/{user}", adminusers.Destroy).Name("admin.users.destroy")
			route.Post("/users/{user}/admin", adminroles.Store).Name("admin.roles.store")
			route.Delete("/users/{user}/admin", adminroles.Destroy).Name("admin.roles.destroy")
			route.Post("/users/{user}/suspension", suspensions.Store).Name("admin.suspensions.store")
			route.Delete("/users/{user}/suspension", suspensions.Destroy).Name("admin.suspensions.destroy")
		})

		route.Get("/settings/billing", subscriptions.Show).Name("subscription.show")
		route.Post("/billing/checkout", checkouts.Store).Name("checkout.store")
		route.Get("/billing/checkout", checkouts.Show).Name("checkout.show")
		route.Post("/billing/portal", billingportal.Store).Name("billingportal.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// public registers the public pages. Only the English ones are named, since
// a route name stands for one address.
func public(route *routing.Router, named bool) {
	name := func(r *routing.Route, n string) {
		if named {
			r.Name(n)
		}
	}

	name(route.Get("/", welcome.Show), "home")
	name(route.Get("/pricing", pricing.Show), "pricing")
	name(route.Get("/learn", learnpages.Index), "learn")
	name(route.Get("/learn/{language}", learnpages.Show), "learn.show")
	name(route.Get("/docs", docspages.Show), "docs")
	name(route.Get("/docs/search.json", docsearch.Show), "docs.search")
	name(route.Get("/docs/{slug...}", docspages.Show), "docs.show")
}
