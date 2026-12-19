package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

func CreateProject(ctx context.Context, name string) (models.Project, error) {
	project := models.Project{Name: name, Slug: str.Slug(name)}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &project)
	})

	return project, err
}
