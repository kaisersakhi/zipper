package operations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r)
	if err != nil {
		return web.Fail(err)
	}

	op, err := model.Related[models.Operation](&project).FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	thread, err := actions.Thread(r, &op)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Operations/Show", inertia.Props{
		"project":    project,
		"operation":  op,
		"thread":     thread,
		"waiting_on": models.WaitingOn(op.Status),
	})
}
