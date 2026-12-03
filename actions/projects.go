package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func CreateProject(ctx context.Context, name string, description *string) (models.Project, error) {
	project := models.Project{Name: name, Description: description}
	if err := model.Create(ctx, &project); err != nil {
		return models.Project{}, err
	}

	return project, nil
}

func UpdateProject(ctx context.Context, project *models.Project, name string, description *string) error {
	return model.Update(ctx, project, db.Values{"name": name, "description": description})
}

// DeleteProject also deletes the project's tasks (the foreign key cascades)...
func DeleteProject(ctx context.Context, project *models.Project) error {
	return model.Delete(ctx, project)
}
