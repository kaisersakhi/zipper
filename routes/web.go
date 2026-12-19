package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/invitations"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/auth/google/redirect", sociallogin.Redirect)
		route.Get("/auth/google/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/admin/invitations", invitations.Index).Name("invitations.index")
		route.Post("/admin/invitations", invitations.Store).Name("invitations.store")
		route.Delete("/admin/invitations/{invitation}", invitations.Destroy).Name("invitations.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
