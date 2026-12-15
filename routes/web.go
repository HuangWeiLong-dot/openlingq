package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/articleimports"
	"app/handlers/audioimports"
	"app/handlers/billingportal"
	"app/handlers/bookimports"
	"app/handlers/checkouts"
	"app/handlers/courses"
	"app/handlers/dashboard"
	"app/handlers/docsearch"
	"app/handlers/docspages"
	"app/handlers/exports"
	"app/handlers/lessonaudio"
	"app/handlers/lessoncompletions"
	"app/handlers/lessons"
	"app/handlers/llmsfull"
	"app/handlers/llmstxt"
	"app/handlers/locale"
	"app/handlers/lookups"
	"app/handlers/onboardingdismissals"
	"app/handlers/pricing"
	"app/handlers/registrations"
	"app/handlers/reviews"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/studylanguages"
	"app/handlers/subscriptions"
	"app/handlers/terms"
	"app/handlers/videoimports"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/pricing", pricing.Show).Name("pricing")
	route.Post("/locale", locale.Update).Name("locale")

	route.Get("/docs", docspages.Show).Name("docs")
	route.Get("/docs/search.json", docsearch.Show).Name("docs.search")
	route.Get("/docs/{slug...}", docspages.Show).Name("docs.show")
	route.Get("/llms.txt", llmstxt.Show).Name("llms")
	route.Get("/llms-full.txt", llmsfull.Show).Name("llms.full")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)

		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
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

		route.Get("/settings/export", exports.Index).Name("exports.index")
		route.Get("/exports/{format}", exports.Show).Name("exports.show")

		route.Get("/settings/tokens", apitokens.Index).Name("tokens.index")
		route.Post("/settings/tokens", apitokens.Store).Name("tokens.store")
		route.Delete("/settings/tokens/{token}", apitokens.Destroy).Name("tokens.destroy")

		route.Get("/settings/billing", subscriptions.Show).Name("subscription.show")
		route.Post("/billing/checkout", checkouts.Store).Name("checkout.store")
		route.Get("/billing/checkout", checkouts.Show).Name("checkout.show")
		route.Post("/billing/portal", billingportal.Store).Name("billingportal.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
