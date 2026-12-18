package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	apicourses "app/handlers/api/courses"
	apidashboard "app/handlers/api/dashboard"
	"app/handlers/api/instance"
	apilessons "app/handlers/api/lessons"
	"app/handlers/api/profile"
	apireviews "app/handlers/api/reviews"
	apisessions "app/handlers/api/sessions"
	"app/handlers/api/socialsessions"
	apiterms "app/handlers/api/terms"
	"app/handlers/apitokens"
	"app/handlers/articleimports"
	"app/handlers/audioimports"
	"app/handlers/bookimports"
	"app/handlers/courses"
	"app/handlers/dailygoals"
	"app/handlers/guidedanswers"
	"app/handlers/guidedattempts"
	"app/handlers/guidedcompletions"
	"app/handlers/guidedcourses"
	"app/handlers/guidedreadings"
	"app/handlers/lessonaudio"
	"app/handlers/lessoncompletions"
	"app/handlers/lessons"
	"app/handlers/lingqcollections"
	"app/handlers/lingqimports"
	"app/handlers/lookups"
	"app/handlers/mcp"
	"app/handlers/minedsentences"
	"app/handlers/reviews"
	"app/handlers/stripewebhooks"
	"app/handlers/studylanguages"
	"app/handlers/terms"
	"app/handlers/videoimports"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// The iOS and Android apps. Described in api/openapi.yaml; the apps send
	// Accept: application/json, so the web handlers reused here answer JSON.
	route.Prefix("/v1").Group(func(route *routing.Router) {
		route.Get("/instance", instance.Show)
		route.Post("/sessions", apisessions.Store)
		route.Post("/sessions/social", socialsessions.Store)

		route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
			route.Delete("/sessions/current", apisessions.Destroy)

			route.Get("/profile", profile.Show)
			route.Put("/profile/study-language", studylanguages.Update)
			route.Get("/dashboard", apidashboard.Show)

			route.Get("/lessons", apilessons.Index)
			route.Post("/lessons", lessons.Store)
			route.Get("/lessons/{lesson}", apilessons.Show)
			route.Patch("/lessons/{lesson}", lessons.Update)
			route.Delete("/lessons/{lesson}", lessons.Destroy)
			route.Get("/lessons/{lesson}/audio", lessonaudio.Show)
			route.Post("/lessons/{lesson}/completion", lessoncompletions.Store)
			route.Delete("/lessons/{lesson}/completion", lessoncompletions.Destroy)

			route.Post("/imports/articles", articleimports.Store)
			route.Post("/imports/videos", videoimports.Store)
			route.Post("/imports/books", bookimports.Store).Limits(web.Limits{Uploads: (bookimports.MaxUploadMB + 1) << 20})
			route.Post("/imports/audio", audioimports.Store).Limits(web.Limits{Uploads: (audioimports.MaxUploadMB + 1) << 20})

			route.Get("/courses/{course}", apicourses.Show)
			route.Delete("/courses/{course}", courses.Destroy)

			route.Get("/terms", apiterms.Index)
			route.Post("/terms", terms.Store)
			route.Delete("/terms/{term}", terms.Destroy)
			route.Get("/lookup", lookups.Show)

			route.Get("/reviews", apireviews.Index)
			route.Post("/reviews", reviews.Store)
			route.Post("/sentences", minedsentences.Store)
			route.Delete("/sentences/{sentence}", minedsentences.Destroy)

			route.Get("/guided", guidedcourses.Index)
			route.Get("/guided/courses/{course}", guidedcourses.Show)
			route.Post("/guided/attempts", guidedattempts.Store)
			route.Get("/guided/attempts/{attempt}", guidedattempts.Show)
			route.Post("/guided/attempts/{attempt}/answers", guidedanswers.Store)
			route.Post("/guided/attempts/{attempt}/completion", guidedcompletions.Store)
			route.Post("/guided/units/{unit}/reading", guidedreadings.Store)
			route.Get("/guided/stats", dailygoals.Show)
			route.Put("/guided/goal", dailygoals.Update)
		})
	})

	// LingQ's own lesson import API, for scripts written for LingQ. They send
	// Authorization: Token with an OpenLingQ API token.
	route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
		for _, version := range []string{"/v2", "/v3"} {
			route.Post(version+"/{language}/lessons", lingqimports.Store)
			route.Post(version+"/{language}/lessons/import", lingqimports.Store)
		}
		route.Get("/v3/{language}/collections/my", lingqcollections.Index)
		route.Post("/v3/{language}/collections", lingqcollections.Store)
	})
}

// Bare routes have no session or CSRF check, for callers that aren't browsers.
func Bare(route *routing.Router, cfg *config.Config) {
	// The Model Context Protocol at /mcp (outside the /api prefix, where MCP
	// clients expect it), authenticated with an API token.
	route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/mcp", mcp.Store).Name("mcp")
		route.Get("/mcp", mcp.Show)
	})

	// Stripe's events, authenticated by their signature.
	route.Post("/stripe/webhook", stripewebhooks.Store).Name("stripe.webhook")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
