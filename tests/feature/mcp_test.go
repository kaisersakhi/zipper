package feature_test

import (
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

type rpcResponse struct {
	Result struct {
		IsError           bool           `json:"isError"`
		StructuredContent map[string]any `json:"structuredContent"`
		Tools             []struct {
			Name string `json:"name"`
		} `json:"tools"`
		ProtocolVersion string `json:"protocolVersion"`
		Instructions    string `json:"instructions"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

var ordersShow = map[string]any{
	"id":      "orders.show",
	"summary": "Show one order with its items",
	"context": "order_detail screen: the user opens an order from their history and may cancel it next.",
	"method":  "GET",
	"path":    "/api/orders/{id}",
	"response_schema": map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id":                map[string]any{"type": "integer"},
			"shipping_estimate": map[string]any{"type": "string"},
			"items": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "object", "properties": map[string]any{"sku": map[string]any{"type": "string"}}},
			},
		},
	},
	"example_response": map[string]any{"id": 7, "shipping_estimate": "2026-12-24", "items": []any{map[string]any{"sku": "A-1"}}},
}

func shop(t *testing.T, client *laraveltest.Client) models.Project {
	t.Helper()

	project, _, err := model.FirstOrCreate[models.Project](client.Context(), db.Values{"slug": "shop"}, db.Values{"name": "Shop"})
	if err != nil {
		t.Fatal(err)
	}

	return project
}

func agent(t *testing.T, client *laraveltest.Client, role models.Role) *laraveltest.Client {
	t.Helper()

	return agentIn(t, client, shop(t, client), role)
}

func agentIn(t *testing.T, client *laraveltest.Client, project models.Project, role models.Role) *laraveltest.Client {
	t.Helper()

	_, token, err := actions.CreateAPIKey(client.Context(), &project, string(role)+"-agent", role, nil)
	if err != nil {
		t.Fatal(err)
	}

	return client.WithToken(token)
}

func rpc(t *testing.T, client *laraveltest.Client, method string, params any) rpcResponse {
	t.Helper()

	return client.PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}).
		AssertOK().
		JSON[rpcResponse]()
}

func call(t *testing.T, client *laraveltest.Client, tool string, args map[string]any) (map[string]any, bool) {
	t.Helper()

	res := rpc(t, client, "tools/call", map[string]any{"name": tool, "arguments": args})
	if res.Error != nil {
		t.Fatalf("%s returned a JSON-RPC error: %s", tool, res.Error.Message)
	}

	return res.Result.StructuredContent, res.Result.IsError
}

func queueIDs(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()

	result, _ := call(t, client, "list_my_queue", nil)

	var ids []string
	for _, op := range result["operations"].([]any) {
		ids = append(ids, op.(map[string]any)["id"].(string))
	}

	return ids
}

func TestTheMCPEndpointRequiresAnAPIKey(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertStatus(http.StatusUnauthorized)
	client.WithToken("zk_wrong").PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).AssertStatus(http.StatusUnauthorized)
}

func TestInitializeDescribesTheWorkflow(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)

	res := rpc(t, frontend, "initialize", map[string]any{"protocolVersion": "2025-03-26"})

	if res.Result.ProtocolVersion != "2025-03-26" {
		t.Errorf("protocol version = %q, want the client's 2025-03-26", res.Result.ProtocolVersion)
	}
	if res.Result.Instructions == "" {
		t.Error("initialize returned no instructions")
	}

	frontend.PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}).AssertStatus(http.StatusAccepted)
}

func TestEachRoleSeesOnlyItsOwnTools(t *testing.T) {
	client := tests.New(t)

	names := func(c *laraveltest.Client) []string {
		var names []string
		for _, tool := range rpc(t, c, "tools/list", nil).Result.Tools {
			names = append(names, tool.Name)
		}

		return names
	}

	frontendTools := names(agent(t, client, models.Frontend))
	if slices.Contains(frontendTools, "accept") || slices.Contains(frontendTools, "mark_done") || !slices.Contains(frontendTools, "request_operation") {
		t.Errorf("frontend tools = %v", frontendTools)
	}

	backendTools := names(agent(t, client, models.Backend))
	if !slices.Contains(backendTools, "accept") || !slices.Contains(backendTools, "mark_done") || slices.Contains(backendTools, "request_operation") {
		t.Errorf("backend tools = %v", backendTools)
	}
}

func TestTheFrontendCannotCallBackendTools(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)

	result, isError := call(t, frontend, "accept", map[string]any{"id": "orders.show"})

	if !isError {
		t.Fatalf("accept by the frontend succeeded: %v", result)
	}
	client.AssertDatabaseHas("operations", db.Values{"key": "orders.show", "status": "requested"})
}

func TestARequestIsPickedUpAndAcceptedByTheBackend(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	backend := agent(t, client, models.Backend)

	result, isError := call(t, frontend, "request_operation", ordersShow)
	if isError || result["created"] != true {
		t.Fatalf("request_operation = %v", result)
	}

	if ids := queueIDs(t, backend); !slices.Equal(ids, []string{"orders.show"}) {
		t.Fatalf("backend queue = %v, want orders.show", ids)
	}

	if result, isError := call(t, backend, "accept", map[string]any{"id": "orders.show"}); isError {
		t.Fatalf("accept = %v", result)
	}

	client.AssertDatabaseHas("operations", db.Values{"key": "orders.show", "status": "agreed", "source": "proposed"})
	client.AssertDatabaseHas("comments", db.Values{"author_role": "backend", "status": "agreed"})

	result, _ = call(t, frontend, "get_operation", map[string]any{"id": "orders.show"})
	if thread := result["thread"].([]any); len(thread) != 1 {
		t.Errorf("thread = %v, want the acceptance comment", thread)
	}
}

func TestASecondRequestForTheSameIDJoinsTheFirst(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)

	again := map[string]any{"id": "orders.show", "summary": "Order details", "context": "admin_order_view screen"}
	result, isError := call(t, frontend, "request_operation", again)

	if isError || result["created"] != false {
		t.Fatalf("second request_operation = %v", result)
	}
	client.AssertDatabaseCount("operations", 1)
	client.AssertDatabaseHas("operations", db.Values{"key": "orders.show", "summary": "Show one order with its items"})
}

func TestTheTurnPassesBackAndForthThroughComments(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	backend := agent(t, client, models.Backend)
	call(t, frontend, "request_operation", ordersShow)

	call(t, backend, "comment", map[string]any{"id": "orders.show", "body": "Do you need items inline, or is a count enough?", "status": "needs_frontend"})

	if ids := queueIDs(t, frontend); !slices.Equal(ids, []string{"orders.show"}) {
		t.Fatalf("frontend queue = %v, want orders.show", ids)
	}
	if ids := queueIDs(t, backend); len(ids) != 0 {
		t.Fatalf("backend queue = %v, want it empty while the frontend answers", ids)
	}

	call(t, frontend, "comment", map[string]any{"id": "orders.show", "body": "Inline, with sku only.", "status": "requested"})

	if ids := queueIDs(t, backend); !slices.Equal(ids, []string{"orders.show"}) {
		t.Fatalf("backend queue = %v, want orders.show back", ids)
	}
	client.AssertDatabaseCount("comments", 2)
}

func TestARoleCannotHandTheTurnToItself(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)

	_, isError := call(t, frontend, "comment", map[string]any{"id": "orders.show", "body": "My turn", "status": "needs_frontend"})

	if !isError {
		t.Fatal("the frontend moved an operation to needs_frontend")
	}
	client.AssertDatabaseEmpty("comments")
}

func TestOnlyARequestedOperationCanBeAccepted(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	backend := agent(t, client, models.Backend)
	call(t, frontend, "request_operation", ordersShow)
	call(t, backend, "accept", map[string]any{"id": "orders.show"})

	_, isError := call(t, backend, "accept", map[string]any{"id": "orders.show"})

	if !isError {
		t.Fatal("an agreed operation was accepted again")
	}
}

func TestTheBackendMarksAnAgreedOperationDoneAndTheFrontendIsTold(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	backend := agent(t, client, models.Backend)
	call(t, frontend, "request_operation", ordersShow)
	call(t, backend, "accept", map[string]any{"id": "orders.show"})
	if ids := queueIDs(t, frontend); len(ids) != 0 {
		t.Fatalf("frontend queue = %v, want it empty while the backend builds", ids)
	}

	if result, isError := call(t, backend, "mark_done", map[string]any{"id": "orders.show"}); isError {
		t.Fatalf("mark_done = %v", result)
	}

	client.AssertDatabaseHas("operations", db.Values{"key": "orders.show", "status": "done"})
	client.AssertDatabaseHas("comments", db.Values{"author_role": "backend", "status": "done"})
	if ids := queueIDs(t, backend); len(ids) != 0 {
		t.Errorf("backend queue = %v, want the done operation gone", ids)
	}
	if ids := queueIDs(t, frontend); !slices.Equal(ids, []string{"orders.show"}) {
		t.Errorf("frontend queue = %v, want the newly done orders.show", ids)
	}
}

func TestOnlyAnAgreedOperationCanBeMarkedDone(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	backend := agent(t, client, models.Backend)
	call(t, frontend, "request_operation", ordersShow)

	if _, isError := call(t, backend, "mark_done", map[string]any{"id": "orders.show"}); !isError {
		t.Error("a requested operation was marked done without being accepted")
	}
	client.AssertDatabaseHas("operations", db.Values{"key": "orders.show", "status": "requested"})

	call(t, backend, "accept", map[string]any{"id": "orders.show"})
	if _, isError := call(t, frontend, "mark_done", map[string]any{"id": "orders.show"}); !isError {
		t.Error("the frontend marked an operation done")
	}
	client.AssertDatabaseHas("operations", db.Values{"key": "orders.show", "status": "agreed"})

	call(t, backend, "mark_done", map[string]any{"id": "orders.show"})
	if _, isError := call(t, backend, "mark_done", map[string]any{"id": "orders.show"}); !isError {
		t.Error("a done operation was marked done again")
	}
	client.AssertDatabaseCount("comments", 2)
}

func TestOperationsAreFoundByNestedFieldAndText(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)

	for _, args := range []map[string]any{
		{"field": "shipping_estimate"},
		{"field": "sku"},
		{"text": "ORDER_DETAIL"},
		{"text": "order", "status": "requested"},
	} {
		result, _ := call(t, frontend, "search_operations", args)
		if found := result["operations"].([]any); len(found) != 1 {
			t.Errorf("search %v found %v, want orders.show", args, found)
		}
	}

	result, _ := call(t, frontend, "search_operations", map[string]any{"field": "ship"})
	if found := result["operations"].([]any); len(found) != 0 {
		t.Errorf("a partial field name matched %v", found)
	}
}

func TestIDsMustFollowTheNamingRules(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)

	for _, id := range []string{"OrderDetails", "orders", "orders.Show", "orders/show"} {
		args := map[string]any{"id": id, "summary": "x", "context": "y"}
		if _, isError := call(t, frontend, "request_operation", args); !isError {
			t.Errorf("request_operation accepted the id %q", id)
		}
	}
	client.AssertDatabaseEmpty("operations")
}

func TestTheFrontendQueueShowsNewlyDoneOperationsOnce(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)

	op, err := actions.FindOperation(client.Context(), shop(t, client).ID, "orders.show")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &op, db.Values{"status": models.Done}); err != nil {
		t.Fatal(err)
	}

	if ids := queueIDs(t, frontend); !slices.Equal(ids, []string{"orders.show"}) {
		t.Fatalf("first look = %v, want orders.show", ids)
	}
	if ids := queueIDs(t, frontend); len(ids) != 0 {
		t.Fatalf("second look = %v, want it empty", ids)
	}
}

func TestTheCatalogListsEveryStatusCompactly(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)

	result, _ := call(t, frontend, "list_catalog", nil)

	entry := result["operations"].([]any)[0].(map[string]any)
	if entry["id"] != "orders.show" || entry["context"] != nil {
		t.Errorf("catalog entry = %v, want a compact orders.show", entry)
	}
}

func TestAnAPIKeyIsCreatedFromTheConsole(t *testing.T) {
	client := tests.New(t)

	shop(t, client)

	client.Command("api-keys:create frontend-agent frontend shop").AssertSuccessful().AssertOutputContains("zk_")
	client.AssertDatabaseHas("api_keys", db.Values{"name": "frontend-agent", "role": "frontend"})

	client.Command("api-keys:create someone admin shop").AssertFailed()
	client.Command("api-keys:create someone frontend nowhere").AssertFailed()
}

func TestEachProjectHasItsOwnOperations(t *testing.T) {
	client := tests.New(t)
	other, err := actions.CreateProject(client.Context(), "Admin Portal")
	if err != nil {
		t.Fatal(err)
	}
	shopFrontend := agent(t, client, models.Frontend)
	portalFrontend := agentIn(t, client, other, models.Frontend)

	call(t, shopFrontend, "request_operation", ordersShow)
	result, _ := call(t, portalFrontend, "request_operation", ordersShow)

	if result["created"] != true {
		t.Fatalf("the second project could not request its own orders.show: %v", result)
	}
	client.AssertDatabaseCount("operations", 2)

	call(t, shopFrontend, "comment", map[string]any{"id": "orders.show", "body": "Only in the shop."})
	result, _ = call(t, portalFrontend, "get_operation", map[string]any{"id": "orders.show"})
	if thread := result["thread"].([]any); len(thread) != 0 {
		t.Errorf("the portal's orders.show shows the shop's comment: %v", thread)
	}
}
