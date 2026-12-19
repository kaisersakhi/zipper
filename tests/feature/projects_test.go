package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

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

	client.Get("/projects").AssertOK().AssertInertia("Projects/Index").AssertProp("projects.0.operations_count", 1)

	client.Get("/projects/shop").
		AssertOK().
		AssertInertia("Projects/Show").
		AssertPropCount("operations", 1).
		AssertProp("operations.0.id", "orders.show").
		AssertProp("operations.0.status", "requested")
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
		AssertProp("waiting_on", "backend").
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
