package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestAnAdminCreatesAProject(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "admin@gmail.com", true)
	signIn(t, client, "admin@gmail.com")

	client.Post("/projects", url.Values{"name": {"Admin Portal"}}).AssertRedirect("/projects/admin-portal")
	client.AssertDatabaseHas("projects", db.Values{"name": "Admin Portal", "slug": "admin-portal"})

	client.Post("/projects", url.Values{"name": {"admin portal"}}).AssertInvalid("name")
	client.AssertDatabaseCount("projects", 1)
}

func TestMembersCannotCreateProjects(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	client.Post("/projects", url.Values{"name": {"Side Project"}}).AssertForbidden()
	client.AssertDatabaseEmpty("projects")
}

func TestAProjectListsEveryTicket(t *testing.T) {
	client := tests.New(t)
	call(t, agent(t, client, models.Frontend), "request_operation", ordersShow)
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	client.Get("/projects").
		AssertOK().
		AssertInertia("Projects/Index").
		AssertProp("projects.0.operations_count", 1).
		AssertProp("projects.0.status_counts.requested", 1)

	client.Get("/projects/shop").
		AssertOK().
		AssertInertia("Projects/Show").
		AssertPropCount("operations", 1).
		AssertProp("operations.0.id", "orders.show").
		AssertProp("operations.0.status", "requested")
}

func TestProjectsShowTheirProgressAndLatestChange(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	backend := agent(t, client, models.Backend)
	call(t, frontend, "request_operation", ordersShow)
	call(t, frontend, "request_operation", map[string]any{"id": "orders.cancel", "summary": "Cancel an order", "context": "order_detail screen"})
	call(t, backend, "accept", map[string]any{"id": "orders.show"})
	if _, err := actions.CreateProject(client.Context(), "Unused"); err != nil {
		t.Fatal(err)
	}
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	accepted, err := actions.FindOperation(client.Context(), shop(t, client).ID, "orders.show")
	if err != nil {
		t.Fatal(err)
	}

	page := client.Get("/projects").
		AssertOK().
		AssertProp("projects.0.status_counts.agreed", 1).
		AssertProp("projects.0.status_counts.requested", 1).
		AssertProp("projects.1.operations_count", 0).
		AssertPropMissing("projects.1.last_change_at")
	if last := page.Prop[time.Time]("projects.0.last_change_at"); !last.Equal(accepted.UpdatedAt) {
		t.Errorf("last_change_at = %s, want %s from the accepted ticket", last, accepted.UpdatedAt)
	}
}

func TestATicketShowsAllItsDetailsAndThread(t *testing.T) {
	client := tests.New(t)
	frontend := agent(t, client, models.Frontend)
	call(t, frontend, "request_operation", ordersShow)
	call(t, frontend, "comment", map[string]any{"id": "orders.show", "body": "Items need a sku."})
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	client.Get("/projects/shop/operations/orders.show").
		AssertOK().
		AssertInertia("Operations/Show").
		AssertProp("operation.id", "orders.show").
		AssertProp("operation.context", ordersShow["context"]).
		AssertProp("operation.example_response.shipping_estimate", "2026-12-24").
		AssertProp("thread.0.body", "Items need a sku.")
}

func TestATicketIsOnlyFoundInItsOwnProject(t *testing.T) {
	client := tests.New(t)
	call(t, agent(t, client, models.Frontend), "request_operation", ordersShow)
	invite(t, client, "admin@gmail.com", true)
	signIn(t, client, "admin@gmail.com")
	client.Post("/projects", url.Values{"name": {"Portal"}})

	client.Get("/projects/portal/operations/orders.show").AssertStatus(http.StatusNotFound)
	client.Get("/projects/nowhere").AssertStatus(http.StatusNotFound)
}

func TestGuestsCannotSeeProjects(t *testing.T) {
	client := tests.New(t)

	client.Get("/projects").AssertRedirect("/login")
	client.Get("/projects/shop/operations/orders.show").AssertRedirect("/login")
}

func TestTheAppIsNamedZipper(t *testing.T) {
	client := tests.New(t)
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	client.Get("/projects").AssertOK().AssertProp("name", "Zipper")
}

func TestAMemberCreatesAKeyAndGetsItsTokenOnce(t *testing.T) {
	client := tests.New(t)
	shop(t, client)
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	page := client.Post("/projects/shop/api-keys", url.Values{"name": {"Kai's frontend"}, "role": {"frontend"}}).
		AssertRedirect("/projects/shop/agents").
		AssertInertia("Projects/Agents").
		AssertProp("keys.0.name", "Kai's frontend").
		AssertProp("keys.0.created_by.email", "member@gmail.com").
		AssertPropMissing("keys.0.key_hash").
		AssertFlash("new_key.role", "frontend")
	token := page.Flash[string]("new_key.token")
	if mcpURL := page.Prop[string]("mcp_url"); !strings.HasSuffix(mcpURL, "/api/mcp") {
		t.Errorf("mcp_url = %q, want it to end in /api/mcp", mcpURL)
	}

	agent := client.WithToken(token)
	if result, _ := call(t, agent, "list_my_queue", nil); result["project"] != "shop" {
		t.Errorf("the new key's queue = %v, want the shop project", result)
	}
	client.AssertDatabaseMissing("api_keys", db.Values{"name": "Kai's frontend", "last_used_at": nil})

	if again := client.Get("/projects/shop/agents").AssertOK(); strings.Contains(again.Body, token) {
		t.Error("the token was shown a second time")
	}
}

func TestKeysNeedAnAgentSideAndAUniqueName(t *testing.T) {
	client := tests.New(t)
	shop(t, client)
	invite(t, client, "member@gmail.com", false)
	signIn(t, client, "member@gmail.com")

	client.Post("/projects/shop/api-keys", url.Values{"name": {"Agent"}, "role": {"human"}}).AssertInvalid("role")
	client.Post("/projects/shop/api-keys", url.Values{"name": {"Agent"}, "role": {"backend"}}).AssertRedirect("/projects/shop/agents")
	client.Post("/projects/shop/api-keys", url.Values{"name": {"Agent"}, "role": {"frontend"}}).AssertInvalid("name")

	client.AssertDatabaseCount("api_keys", 1)
}

func TestOnlyTheCreatorOrAnAdminRevokesAKey(t *testing.T) {
	client := tests.New(t)
	project := shop(t, client)
	invite(t, client, "admin@gmail.com", true)
	invite(t, client, "member@gmail.com", false)
	key, _, err := actions.CreateAPIKey(client.Context(), &project, "console key", models.Backend, nil)
	if err != nil {
		t.Fatal(err)
	}

	signIn(t, client, "member@gmail.com")
	client.Delete(fmt.Sprintf("/projects/shop/api-keys/%d", key.ID)).AssertForbidden()
	client.Post("/logout", nil)

	signIn(t, client, "admin@gmail.com")
	client.Delete(fmt.Sprintf("/projects/shop/api-keys/%d", key.ID)).AssertRedirect("/projects/shop/agents")
	client.AssertModelMissing(&key)
}

func TestARevokedKeyCanNoLongerConnect(t *testing.T) {
	client := tests.New(t)
	project := shop(t, client)
	_, token, err := actions.CreateAPIKey(client.Context(), &project, "temp", models.Frontend, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("api_keys").WhereEq("name", "temp").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).PostJSON("/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}).
		AssertStatus(http.StatusUnauthorized)
}
