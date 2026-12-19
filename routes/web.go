package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apikeys"
	"app/handlers/invitations"
	"app/handlers/operations"
	"app/handlers/projects"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.RedirectRoute("projects.index") })

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/google/redirect", sociallogin.Redirect)
		route.Get("/auth/google/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", func(*web.Request) *web.Response { return web.RedirectRoute("projects.index") }).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/projects", projects.Index).Name("projects.index")
		route.Post("/projects", projects.Store).Name("projects.store")
		route.Get("/projects/{project}", projects.Show).Name("projects.show")
		route.Get("/projects/{project}/operations/{operation}", operations.Show).Name("operations.show")
		route.Get("/projects/{project}/agents", projects.Agents).Name("projects.agents")
		route.Post("/projects/{project}/api-keys", apikeys.Store).Name("apikeys.store")
		route.Delete("/projects/{project}/api-keys/{api_key}", apikeys.Destroy).Name("apikeys.destroy")

		route.Get("/admin/invitations", invitations.Index).Name("invitations.index")
		route.Post("/admin/invitations", invitations.Store).Name("invitations.store")
		route.Delete("/admin/invitations/{invitation}", invitations.Destroy).Name("invitations.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
