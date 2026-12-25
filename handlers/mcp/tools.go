package mcp

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const instructions = `This server is the shared API contract between a frontend agent and a backend agent. It stores operations: one record per API action, identified as resource.action. Your API key belongs to one project, and every tool works inside that project.

Naming rules:
- Format is resource.action in lowercase snake_case: orders.show, order_items.list, cart.add_item.
- Resources are plural nouns, matching the backend's context or schema name where one exists.
- Standard actions are list, show, create, update, delete. Anything else is a verb naming the domain action, such as cancel or apply_coupon.
- The id is also the OpenAPI operationId.

Workflow:
- Start every session with list_my_queue; it returns what is waiting on your role.
- Frontend: before requesting anything, look it up with get_operation using the id the naming rules predict, then search_operations by response field or text, then read list_catalog. An operation in any status counts as existing. Only call request_operation when nothing fits, and give a realistic example_response so you can mock the screen right away.
- Backend: for each requested operation, either accept it, or comment with status needs_frontend to ask the frontend a question. Build what you accepted, and call mark_done once the endpoint works in the real code.
- Use comment to talk in an operation's thread; pass a status to hand the turn to the other side.
- Once an operation is done, its shape is not reopened; a breaking change becomes a new operation.
Every result includes a hint about what to do next.`

type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`

	roles []models.Role
	call  func(r *web.Request, key *models.APIKey, args jsontext.Value) (map[string]any, error)
}

var bothSides = []models.Role{models.Frontend, models.Backend}

var tools = []tool{
	{
		Name:        "get_operation",
		Description: "Look up one operation by its exact resource.action id. Returns the operation, its thread of comments, and whose turn it is.",
		InputSchema: object(map[string]any{"id": idProperty}, "id"),
		roles:       bothSides,
		call:        getOperation,
	},
	{
		Name:        "search_operations",
		Description: "Find operations in any status by a response field name (exact match, at any depth) and/or free text over id, summary and context.",
		InputSchema: object(map[string]any{
			"field":  map[string]any{"type": "string", "description": "A response field name, such as shipping_estimate."},
			"text":   map[string]any{"type": "string", "description": "Case-insensitive text to find in the id, summary or context."},
			"status": statusProperty(models.Statuses...),
		}),
		roles: bothSides,
		call:  searchOperations,
	},
	{
		Name:        "list_catalog",
		Description: "List every operation in compact form (id, status, method, path, summary, fields). Read it when lookup and search find nothing.",
		InputSchema: object(map[string]any{"status": statusProperty(models.Statuses...)}),
		roles:       bothSides,
		call:        listCatalog,
	},
	{
		Name:        "request_operation",
		Description: "Ask the backend for a new operation. If the id already exists, nothing is changed and the existing operation is returned.",
		InputSchema: object(map[string]any{
			"id":               idProperty,
			"summary":          map[string]any{"type": "string", "description": "One line on what it does."},
			"context":          map[string]any{"type": "string", "description": "Why it is needed: the screen, the user action, and what the user does next."},
			"method":           map[string]any{"type": "string", "enum": []string{"GET", "POST", "PUT", "PATCH", "DELETE"}},
			"path":             map[string]any{"type": "string", "description": "Proposed path, such as /api/orders/{id}."},
			"request_schema":   map[string]any{"type": "object", "description": "JSON Schema of the request body or query."},
			"response_schema":  map[string]any{"type": "object", "description": "JSON Schema of the response. Its property names become searchable fields."},
			"example_response": map[string]any{"description": "A realistic sample response to mock the screen with."},
		}, "id", "summary", "context"),
		roles: []models.Role{models.Frontend},
		call:  requestOperation,
	},
	{
		Name:        "list_my_queue",
		Description: "List the operations waiting on your role. Call it at the start of every session.",
		InputSchema: object(map[string]any{}),
		roles:       bothSides,
		call:        listMyQueue,
	},
	{
		Name:        "comment",
		Description: "Add a comment to an operation's thread. Pass status to hand the turn over: the backend uses needs_frontend to ask the frontend something, and the frontend uses requested to hand it back.",
		InputSchema: object(map[string]any{
			"id":     idProperty,
			"body":   map[string]any{"type": "string"},
			"status": statusProperty(models.Requested, models.NeedsFrontend),
		}, "id", "body"),
		roles: bothSides,
		call:  comment,
	},
	{
		Name:        "accept",
		Description: "Agree to build a requested operation with its proposed shape. Moves it to agreed.",
		InputSchema: object(map[string]any{"id": idProperty}, "id"),
		roles:       []models.Role{models.Backend},
		call:        accept,
	},
	{
		Name:        "mark_done",
		Description: "Report that an agreed operation is built and its endpoint works in the real code with the agreed shape. Moves it to done, which tells the frontend to replace its mock. This cannot be undone.",
		InputSchema: object(map[string]any{"id": idProperty}, "id"),
		roles:       []models.Role{models.Backend},
		call:        markDone,
	},
}

var idProperty = map[string]any{
	"type":        "string",
	"pattern":     models.OperationIDPattern,
	"description": "resource.action, such as orders.show.",
}

func toolsFor(role models.Role) []tool {
	var allowed []tool
	for _, t := range tools {
		if role == models.Human || slices.Contains(t.roles, role) {
			allowed = append(allowed, t)
		}
	}

	return allowed
}

func toolNamed(name string) (tool, bool) {
	i := slices.IndexFunc(tools, func(t tool) bool { return t.Name == name })
	if i < 0 {
		return tool{}, false
	}

	return tools[i], true
}

type idArgs struct {
	ID string `json:"id"`
}

func (a *idArgs) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.ID, rule.Required, rule.Regex(models.OperationIDPattern)))
}

func getOperation(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[idArgs](r, raw)
	if err != nil {
		return nil, err
	}

	op, err := actions.FindOperation(r, key.ProjectID, args.ID)
	if err != nil {
		return nil, err
	}

	thread, err := actions.Thread(r, &op)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"operation":  op,
		"thread":     thread,
		"waiting_on": models.WaitingOn(op.Status),
		"hint":       statusHint(op, key.Role),
	}, nil
}

type searchArgs struct {
	Field  string        `json:"field"`
	Text   string        `json:"text"`
	Status models.Status `json:"status"`
}

func (a *searchArgs) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.Status, rule.In(models.Statuses...)))
}

func searchOperations(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[searchArgs](r, raw)
	if err != nil {
		return nil, err
	}

	ops, err := actions.Search(r, key.ProjectID, actions.SearchFilters{Field: args.Field, Text: args.Text, Status: args.Status})
	if err != nil {
		return nil, err
	}

	hint := "Read each match with get_operation before requesting a new one; an operation in any status counts as existing."
	if len(ops) == 0 {
		hint = "Nothing matched. Read list_catalog before calling request_operation."
	}

	return map[string]any{"operations": entries(ops), "hint": hint}, nil
}

type catalogArgs struct {
	Status models.Status `json:"status"`
}

func (a *catalogArgs) Rules() validation.Rules {
	return validation.For(a, rule.Field(&a.Status, rule.In(models.Statuses...)))
}

func listCatalog(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[catalogArgs](r, raw)
	if err != nil {
		return nil, err
	}

	ops, err := actions.Search(r, key.ProjectID, actions.SearchFilters{Status: args.Status})
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"operations": entries(ops),
		"hint":       "If one of these gives you the data or action you need, use it, even if it is not done yet. Otherwise call request_operation.",
	}, nil
}

type requestArgs struct {
	ID              string  `json:"id"`
	Summary         string  `json:"summary"`
	Context         string  `json:"context"`
	Method          *string `json:"method"`
	Path            *string `json:"path"`
	RequestSchema   any     `json:"request_schema"`
	ResponseSchema  any     `json:"response_schema"`
	ExampleResponse any     `json:"example_response"`
}

func (a *requestArgs) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.ID, rule.Required, rule.Regex(models.OperationIDPattern)),
		rule.Field(&a.Summary, rule.Required, rule.Max(255)),
		rule.Field(&a.Context, rule.Required),
		rule.Field(&a.Method, rule.In("GET", "POST", "PUT", "PATCH", "DELETE")),
		rule.Field(&a.Path, rule.Max(255)),
	)
}

func requestOperation(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[requestArgs](r, raw)
	if err != nil {
		return nil, err
	}

	op, created, err := actions.RequestOperation(r, key.ProjectID, actions.OperationRequest{
		Key:             args.ID,
		Summary:         args.Summary,
		Context:         args.Context,
		Method:          args.Method,
		Path:            args.Path,
		RequestSchema:   args.RequestSchema,
		ResponseSchema:  args.ResponseSchema,
		ExampleResponse: args.ExampleResponse,
	})
	if err != nil {
		return nil, err
	}

	if !created {
		return map[string]any{
			"operation": op,
			"created":   false,
			"hint":      fmt.Sprintf("%s already exists with status %s, so nothing was changed. Use it, and comment on it if its shape does not cover your screen.", op.Key, op.Status),
		}, nil
	}

	return map[string]any{
		"operation": op,
		"created":   true,
		"hint":      "Filed and waiting on the backend. Mock the screen from example_response, and check list_my_queue in later sessions for replies.",
	}, nil
}

func listMyQueue(r *web.Request, key *models.APIKey, _ jsontext.Value) (map[string]any, error) {
	ops, err := actions.Queue(r, key)
	if err != nil {
		return nil, err
	}

	hint := "Nothing is waiting on you."
	if len(ops) > 0 {
		hint = queueHints[key.Role]
	}

	return map[string]any{"project": key.Project.Slug, "role": key.Role, "operations": entries(ops), "hint": hint}, nil
}

var queueHints = map[models.Role]string{
	models.Backend:  "Read each with get_operation. Accept a requested operation whose shape works, or comment with status needs_frontend to ask a question. Agreed operations are yours to build: call mark_done on each one whose endpoint already works.",
	models.Frontend: "Operations in needs_frontend have a question for you in their thread: read it with get_operation and answer with comment and status requested. Done operations now exist in the real code: replace your mock with the real call.",
	models.Human:    "These need a product decision. Read each thread with get_operation.",
}

type commentArgs struct {
	ID     string         `json:"id"`
	Body   string         `json:"body"`
	Status *models.Status `json:"status"`
}

func (a *commentArgs) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.ID, rule.Required, rule.Regex(models.OperationIDPattern)),
		rule.Field(&a.Body, rule.Required),
		rule.Field(&a.Status, rule.In(models.Statuses...)),
	)
}

func comment(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[commentArgs](r, raw)
	if err != nil {
		return nil, err
	}

	added, err := actions.CommentOn(r, key.ProjectID, key.Role, args.ID, args.Body, args.Status)
	if err != nil {
		return nil, err
	}

	hint := "Comment added; the turn did not change."
	if args.Status != nil {
		hint = fmt.Sprintf("Comment added and %s is now %s, waiting on the %s.", args.ID, *args.Status, models.WaitingOn(*args.Status))
	}

	return map[string]any{"comment": added, "hint": hint}, nil
}

func accept(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[idArgs](r, raw)
	if err != nil {
		return nil, err
	}

	op, err := actions.Accept(r, key.ProjectID, args.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"operation": op,
		"hint":      "Agreed. Build it with this id as its OpenAPI operationId; call mark_done when the endpoint works, so the frontend can replace its mock.",
	}, nil
}

func markDone(r *web.Request, key *models.APIKey, raw jsontext.Value) (map[string]any, error) {
	args, err := decode[idArgs](r, raw)
	if err != nil {
		return nil, err
	}

	op, err := actions.MarkDone(r, key.ProjectID, args.ID)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"operation": op,
		"hint":      "Done. The frontend sees it in its queue and replaces its mock. Its shape is now fixed; a breaking change becomes a new operation.",
	}, nil
}

func statusHint(op models.Operation, role models.Role) string {
	switch {
	case op.Status == models.Done:
		return "This exists in the real code. Call it directly."
	case models.WaitingOn(op.Status) == role:
		return "This is waiting on you."
	case role == models.Frontend:
		return fmt.Sprintf("Already %s. Use it rather than requesting a duplicate: mock from example_response until it is done, and comment if its shape does not cover your screen.", op.Status)
	}

	return fmt.Sprintf("Currently %s, waiting on the %s.", op.Status, models.WaitingOn(op.Status))
}

func entries(ops []models.Operation) []models.Entry {
	list := make([]models.Entry, 0, len(ops))
	for _, op := range ops {
		list = append(list, op.Entry())
	}

	return list
}

type invalidArguments struct {
	failed validation.Errors
}

func (e invalidArguments) Error() string {
	var lines []string
	for field, messages := range e.failed.All() {
		lines = append(lines, field+": "+strings.Join(messages, " "))
	}

	return "Invalid arguments. " + strings.Join(lines, "; ")
}

func decode[T any, P interface {
	*T
	Rules() validation.Rules
}](r *web.Request, raw jsontext.Value) (T, error) {
	var args T
	if err := json.Unmarshal(raw, &args); err != nil {
		return args, invalidArguments{failed: validation.Errors{{Field: "arguments", Messages: []string{err.Error()}}}}
	}

	failed, err := validation.Validate(r, P(&args))
	if err != nil {
		return args, err
	}
	if len(failed) > 0 {
		return args, invalidArguments{failed: failed}
	}

	return args, nil
}

func object(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

func statusProperty(statuses ...models.Status) map[string]any {
	return map[string]any{"type": "string", "enum": statuses}
}
