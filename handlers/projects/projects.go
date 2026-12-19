package projects

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewProject struct {
	Name string `json:"name"`
}

func (f *NewProject) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	projects, err := model.Query[models.Project]().WithCount("operations").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Index", inertia.Props{"projects": projects})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateProject()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewProject]()
	if err != nil {
		return web.Fail(err)
	}

	project, err := actions.CreateProject(r, form.Name)
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "A project with that name already exists.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("projects.show", &project)
}

func Show(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	operations, err := actions.Search(r, project.ID, actions.SearchFilters{})
	if err != nil {
		return web.Fail(err)
	}

	entries := make([]models.Entry, 0, len(operations))
	for _, op := range operations {
		entries = append(entries, op.Entry())
	}

	return inertia.Render("Projects/Show", inertia.Props{"project": project, "operations": entries})
}

// Agents shows a project's API keys and how to connect an agent with one.
func Agents(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	keys, err := model.Related[models.APIKey](&project).With("created_by").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Agents", inertia.Props{
		"project": project,
		"keys":    keys,
		"mcp_url": config.From(r).App.URL + "/api/mcp",
	})
}
