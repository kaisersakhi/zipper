package sociallogin

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Google)
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Google)
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return refuse(r, "Google did not confirm your email address.")
	}

	invitation, err := models.InvitationFor(r, email)
	if db.IsNotFound(err) {
		return refuse(r, email+" is not on the invite list. Ask an admin to add it.")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.SignInUser(r, profile, &invitation)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard")
}

func refuse(r *web.Request, message string) *web.Response {
	inertia.Flash(r, "error", message)

	return web.RedirectRoute("login")
}
