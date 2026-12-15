// Package mcp serves the Model Context Protocol endpoint for AI assistants.
package mcp

import (
	"encoding/json"
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/mcpserver"
	"app/models"
)

// Store answers one JSON-RPC message, or a batch of them. The server keeps no
// session, so each request stands on its own.
func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	var batch []mcpserver.Request
	if err := json.Unmarshal(body, &batch); err == nil {
		var responses []*mcpserver.Response
		for _, req := range batch {
			if res := mcpserver.Handle(r, user, req); res != nil {
				responses = append(responses, res)
			}
		}
		if len(responses) == 0 {
			return web.Text("").WithStatus(http.StatusAccepted)
		}

		return web.JSON(responses)
	}

	var req mcpserver.Request
	if err := json.Unmarshal(body, &req); err != nil || req.Method == "" {
		return web.JSON(mcpserver.Response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &mcpserver.Error{Code: -32700, Message: "parse error"}}).
			WithStatus(http.StatusBadRequest)
	}

	res := mcpserver.Handle(r, user, req)
	if res == nil {
		return web.Text("").WithStatus(http.StatusAccepted)
	}

	return web.JSON(res)
}

// Show answers GET, which clients use to open a server-sent event stream.
// This server never sends messages of its own, so it has none to offer.
func Show(r *web.Request) *web.Response {
	return web.Text("This MCP server doesn't stream; send JSON-RPC messages with POST.").
		WithStatus(http.StatusMethodNotAllowed).
		WithHeader("Allow", "POST")
}
