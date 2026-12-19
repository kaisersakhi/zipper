package invitations

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewInvitation struct {
	Email string `json:"email"`
	Admin bool   `json:"admin"`
}

func (f *NewInvitation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().With("invited_by").OrderBy("email").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Invitations", inertia.Props{"invitations": invitations})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	invitation := models.Invitation{
		Email:       models.NormalizeEmail(form.Email),
		Admin:       form.Admin,
		InvitedByID: &models.CurrentUser(r).ID,
	}
	err = db.Transaction(r, func(ctx context.Context) error { return model.Create(ctx, &invitation) })
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "That email is already on the list.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", invitation.Email+" can now sign in with Google.")

	return web.RedirectRoute("invitations.index")
}

func Destroy(r *web.Request) *web.Response {
	invitation, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteInvitation(&invitation)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", invitation.Email+" was removed and can no longer sign in.")

	return web.RedirectRoute("invitations.index")
}
