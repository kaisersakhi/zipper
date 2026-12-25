package actions

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// ProjectsWithProgress returns every project with how many operations it has in
// each status and when one last changed status.
func ProjectsWithProgress(ctx context.Context) ([]models.Project, error) {
	projects, err := model.Query[models.Project]().WithCount("operations").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	type progress struct {
		ProjectID    int64
		Status       models.Status
		Operations   int
		LastChangeAt time.Time
	}
	rows, err := db.Table("operations").
		Select("project_id", "status").
		SelectRaw("count(*) as operations, max(updated_at) as last_change_at").
		GroupBy("project_id", "status").
		Get[progress](ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[int64]*models.Project, len(projects))
	for i := range projects {
		projects[i].StatusCounts = map[models.Status]int{}
		byID[projects[i].ID] = &projects[i]
	}

	for _, row := range rows {
		project, ok := byID[row.ProjectID]
		if !ok {
			continue
		}

		project.StatusCounts[row.Status] = row.Operations
		if project.LastChangeAt == nil || row.LastChangeAt.After(*project.LastChangeAt) {
			project.LastChangeAt = &row.LastChangeAt
		}
	}

	return projects, nil
}

func CreateProject(ctx context.Context, name string) (models.Project, error) {
	project := models.Project{Name: name, Slug: str.Slug(name)}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &project)
	})

	return project, err
}
