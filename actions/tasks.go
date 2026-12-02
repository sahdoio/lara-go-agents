package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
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

type NewTask struct {
	ProjectID   int64
	Title       string
	Description *string
	DueOn       *date.Date
	AssigneeID  *int64
}

func CreateTask(ctx context.Context, input NewTask) (models.Task, error) {
	task := models.Task{
		ProjectID:   input.ProjectID,
		AssigneeID:  input.AssigneeID,
		Title:       input.Title,
		Description: input.Description,
		Status:      models.TaskTodo,
		DueOn:       input.DueOn,
	}
	if err := model.Create(ctx, &task); err != nil {
		return models.Task{}, err
	}

	return task, nil
}

func UpdateTaskStatus(ctx context.Context, task *models.Task, status models.TaskStatus) error {
	return model.Update(ctx, task, db.Values{"status": status})
}

func AssignTask(ctx context.Context, task *models.Task, assigneeID int64) error {
	return model.Update(ctx, task, db.Values{"assignee_id": assigneeID})
}

type TaskFilters struct {
	ProjectID  int64
	AssigneeID int64
	Status     models.TaskStatus
	Overdue    bool
}

func ListTasks(ctx context.Context, filters TaskFilters) ([]models.Task, error) {
	query := model.Query[models.Task]().With("project", "assignee")

	if filters.ProjectID != 0 {
		query = query.Where("project_id", "=", filters.ProjectID)
	}
	if filters.AssigneeID != 0 {
		query = query.Where("assignee_id", "=", filters.AssigneeID)
	}
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}
	if filters.Overdue {
		query = query.Where("status", "!=", models.TaskDone).Where("due_on", "<", date.Today(ctx))
	}

	return query.OrderBy("due_on").OrderBy("id").Limit(50).Get(ctx)
}

// NotifyTaskAssignee records a task_assigned notification; delivery follows the usual notification flow...
func NotifyTaskAssignee(ctx context.Context, task models.Task) error {
	if task.AssigneeID == nil {
		return nil
	}

	assignee, err := model.Find[models.User](ctx, *task.AssigneeID)
	if err != nil {
		return err
	}

	project, err := model.Find[models.Project](ctx, task.ProjectID)
	if err != nil {
		return err
	}

	body := fmt.Sprintf("You were assigned the task %q in the %s project.", task.Title, project.Name)
	if task.DueOn != nil {
		body += " It's due on " + task.DueOn.Format("Monday, January 2") + "."
	}

	_, err = RecordNotification(ctx, &assignee, models.NotificationTaskAssigned, models.ChannelMail, body)

	return err
}
