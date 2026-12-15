// Package mcpserver is openlingq's Model Context Protocol server. It lets an
// AI assistant read the user's vocabulary and progress, and create lessons,
// over MCP's stateless Streamable HTTP transport.
package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"app/models"
)

const latestVersion = "2025-06-18"

var versions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

const instructions = `openlingq is the user's language-learning library. Use get_progress to see which languages they study and how many words they know. Use list_words to read their known and learning words, then write texts made mostly of words they know (about 95%) with a few new ones, and save them with create_lesson so they can read them in openlingq.`

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (r Request) IsNotification() bool {
	return len(r.ID) == 0
}

// Handle answers one JSON-RPC message for a user. Notifications get no answer.
func Handle(ctx context.Context, user *models.User, req Request) *Response {
	if req.IsNotification() {
		return nil
	}

	result, err := dispatch(ctx, user, req)
	if err != nil {
		var rpcErr *Error
		if !errors.As(err, &rpcErr) {
			rpcErr = &Error{Code: -32603, Message: err.Error()}
		}

		return &Response{JSONRPC: "2.0", ID: req.ID, Error: rpcErr}
	}

	return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}
}

func (e *Error) Error() string {
	return e.Message
}

func dispatch(ctx context.Context, user *models.User, req Request) (any, error) {
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)

		version := latestVersion
		if slices.Contains(versions, params.ProtocolVersion) {
			version = params.ProtocolVersion
		}

		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]string{"name": "openlingq", "version": "1.0.0"},
			"instructions":    instructions,
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": toolList()}, nil
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil, &Error{Code: -32602, Message: "invalid params"}
		}

		return call(ctx, user, params.Name, params.Arguments)
	}

	return nil, &Error{Code: -32601, Message: fmt.Sprintf("method %q not found", req.Method)}
}

// call runs a tool. A tool's own failure, like a bad argument, is a result
// with isError set, so the assistant can read it and try again.
func call(ctx context.Context, user *models.User, name string, arguments json.RawMessage) (any, error) {
	i := slices.IndexFunc(tools, func(t tool) bool { return t.Name == name })
	if i < 0 {
		return nil, &Error{Code: -32602, Message: fmt.Sprintf("unknown tool %q", name)}
	}
	if len(arguments) == 0 {
		arguments = json.RawMessage("{}")
	}

	output, err := tools[i].run(ctx, user, arguments)
	if err != nil {
		return map[string]any{
			"content": []map[string]string{{"type": "text", "text": err.Error()}},
			"isError": true,
		}, nil
	}

	text, err := json.Marshal(output)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"content":           []map[string]string{{"type": "text", "text": string(text)}},
		"structuredContent": output,
		"isError":           false,
	}, nil
}
