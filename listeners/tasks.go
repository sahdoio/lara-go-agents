package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func NotifyAssigneeOfNewTask(ctx context.Context, e model.Created[models.Task]) error {
	return actions.NotifyTaskAssignee(ctx, e.Model)
}

func NotifyAssigneeOfReassignedTask(ctx context.Context, e model.Updated[models.Task]) error {
	if _, changed := e.Changed("assignee_id"); !changed {
		return nil
	}

	return actions.NotifyTaskAssignee(ctx, e.Model)
}
