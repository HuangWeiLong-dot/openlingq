package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/mcp"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
}

// MCP serves the Model Context Protocol at /mcp (outside the /api prefix, where
// MCP clients expect it), authenticated with an API token.
func MCP(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.Via(apitokens.User), auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/mcp", mcp.Store).Name("mcp")
		route.Get("/mcp", mcp.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
