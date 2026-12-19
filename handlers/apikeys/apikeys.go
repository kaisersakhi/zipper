package apikeys

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewAPIKey struct {
	Name string      `json:"name"`
	Role models.Role `json:"role"`
}

func (f *NewAPIKey) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Role, rule.Required, rule.In(models.AgentRoles...)),
	)
}

// Store issues a key and flashes its token once, because only the token's
// hash is kept and the page cannot show it again.
func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.CreateAPIKey()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewAPIKey]()
	if err != nil {
		return web.Fail(err)
	}

	key, token, err := actions.CreateAPIKey(r, &project, form.Name, form.Role, models.CurrentUser(r))
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "This project already has a key with that name.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "new_key", map[string]any{"name": key.Name, "role": key.Role, "token": token})

	return web.Redirect("/projects/" + project.Slug + "/agents")
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	key, err := model.Related[models.APIKey](&project).FromRoute(r, "api_key")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteAPIKey(&key)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Revoked "+key.Name+". Agents using it can no longer connect.")

	return web.Redirect("/projects/" + project.Slug + "/agents")
}
