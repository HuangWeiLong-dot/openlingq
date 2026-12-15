package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/mcp"
	"app/handlers/stripewebhooks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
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
