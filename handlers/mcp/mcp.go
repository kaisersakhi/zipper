// Package mcp serves the contract service to coding agents over MCP's
// Streamable HTTP transport: each POST carries one JSON-RPC message, and the
// reply is plain JSON because no tool needs to stream.
package mcp

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const latestProtocol = "2025-06-18"

var protocols = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

type message struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Method  string         `json:"method"`
	Params  jsontext.Value `json:"params"`
}

// Key authenticates an agent by the bearer token of its API key.
func Key(r *web.Request) (*models.APIKey, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	key, err := actions.FindAPIKey(r, token)
	if err != nil {
		return auth.Found(&key, err)
	}

	if err := actions.TouchAPIKey(r, &key); err != nil {
		return nil, err
	}

	return &key, nil
}

func Store(r *web.Request) *web.Response {
	msg, err := r.JSON[message]()
	if err != nil {
		return reply(nil, nil, &rpcError{Code: -32700, Message: "Send one JSON-RPC message as a JSON object."})
	}

	if len(msg.ID) == 0 {
		return web.NoContent().WithStatus(http.StatusAccepted)
	}

	switch msg.Method {
	case "initialize":
		return reply(msg.ID, initialize(msg.Params), nil)
	case "ping":
		return reply(msg.ID, map[string]any{}, nil)
	case "tools/list":
		return reply(msg.ID, map[string]any{"tools": toolsFor(models.CurrentKey(r).Role)}, nil)
	case "tools/call":
		result, rpcErr, err := callTool(r, msg.Params)
		if err != nil {
			return web.Fail(err)
		}

		return reply(msg.ID, result, rpcErr)
	}

	return reply(msg.ID, nil, &rpcError{Code: -32601, Message: "Method not found: " + msg.Method})
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func reply(id jsontext.Value, result any, rpcErr *rpcError) *web.Response {
	if id == nil {
		id = jsontext.Value("null")
	}

	body := map[string]any{"jsonrpc": "2.0", "id": id}
	if rpcErr != nil {
		body["error"] = rpcErr
	} else {
		body["result"] = result
	}

	return web.JSON(body)
}

func initialize(params jsontext.Value) map[string]any {
	var req struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &req)

	version := latestProtocol
	if slices.Contains(protocols, req.ProtocolVersion) {
		version = req.ProtocolVersion
	}

	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
		"serverInfo":      map[string]any{"name": "zipper", "version": "0.1.0"},
		"instructions":    instructions,
	}
}

func callTool(r *web.Request, params jsontext.Value) (map[string]any, *rpcError, error) {
	var call struct {
		Name      string         `json:"name"`
		Arguments jsontext.Value `json:"arguments"`
	}
	if err := json.Unmarshal(params, &call); err != nil {
		return nil, &rpcError{Code: -32602, Message: "tools/call needs a name and arguments."}, nil
	}

	t, ok := toolNamed(call.Name)
	if !ok {
		return nil, &rpcError{Code: -32602, Message: "Unknown tool: " + call.Name}, nil
	}

	key := models.CurrentKey(r)
	if !slices.Contains(t.roles, key.Role) && key.Role != models.Human {
		return toolError("The "+string(key.Role)+" role cannot call "+t.Name+". Call tools/list to see the tools your role may use.", ""), nil, nil
	}

	if len(call.Arguments) == 0 {
		call.Arguments = jsontext.Value("{}")
	}

	payload, err := t.call(r, key, call.Arguments)

	var refusal actions.Refusal
	var invalid invalidArguments
	switch {
	case errors.As(err, &invalid):
		return toolError(invalid.Error(), "Check the arguments against the tool's input schema. Operation ids are resource.action in lowercase snake_case, such as orders.show."), nil, nil
	case errors.As(err, &refusal):
		return toolError(refusal.Error(), "Call get_operation to see its status and thread."), nil, nil
	case db.IsNotFound(err):
		return toolError("No operation has that id.", "Search by field or text, read list_catalog, and only then request_operation if nothing fits."), nil, nil
	case err != nil:
		return nil, nil, err
	}

	return toolResult(payload, false), nil, nil
}

func toolError(message, hint string) map[string]any {
	payload := map[string]any{"error": message}
	if hint != "" {
		payload["hint"] = hint
	}

	return toolResult(payload, true)
}

func toolResult(payload map[string]any, isError bool) map[string]any {
	text, err := json.Marshal(payload)
	if err != nil {
		text = []byte(`{"error":"The result could not be encoded."}`)
	}

	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": string(text)}},
		"structuredContent": payload,
		"isError":           isError,
	}
}
