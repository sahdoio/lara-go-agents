package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/tmc/langchaingo/llms"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/models"
)

// Tool pairs the schema the model sees with the Go function that runs it.
// Every run validates the model's arguments and then calls an action...
type Tool struct {
	Definition llms.Tool
	Run        func(ctx context.Context, arguments string) (any, error)
}

var statuses = []models.TaskStatus{models.TaskTodo, models.TaskInProgress, models.TaskDone}

func Tools() []Tool {
	return []Tool{
		tool("list_projects", "List every project with its ID. Call this to find a project's ID before creating or filtering tasks.",
			schema(nil), listProjects),
		tool("create_project", "Create a project. Names are unique.",
			schema(map[string]any{
				"name":        prop("string", "The project's name."),
				"description": prop("string", "Optional short description."),
			}, "name"), createProject),
		tool("list_users", "List the team members (ID, name, email) who can be assigned tasks. Optionally search by name or email.",
			schema(map[string]any{
				"search": prop("string", "Optional part of a name or email, case-insensitive."),
			}), listUsers),
		tool("list_tasks", "List up to 50 tasks with their project, assignee, status and due date. All filters are optional and combine with AND.",
			schema(map[string]any{
				"project_id":  prop("integer", "Only tasks in this project."),
				"assignee_id": prop("integer", "Only tasks assigned to this user."),
				"status":      enum("Only tasks with this status."),
				"overdue":     prop("boolean", "Only tasks that aren't done and whose due date has passed."),
			}), listTasks),
		tool("create_task", "Create a task in a project, optionally assigned and with a due date. The assignee gets an email.",
			schema(map[string]any{
				"project_id":  prop("integer", "The project's ID, from list_projects."),
				"title":       prop("string", "A short title."),
				"description": prop("string", "Optional details."),
				"due_on":      prop("string", "Optional due date, as YYYY-MM-DD."),
				"assignee_id": prop("integer", "Optional user ID, from list_users."),
			}, "project_id", "title"), createTask),
		tool("update_task_status", "Change a task's status.",
			schema(map[string]any{
				"task_id": prop("integer", "The task's ID."),
				"status":  enum("The new status."),
			}, "task_id", "status"), updateTaskStatus),
		tool("assign_task", "Assign a task to a user, replacing any current assignee. The assignee gets an email.",
			schema(map[string]any{
				"task_id":     prop("integer", "The task's ID."),
				"assignee_id": prop("integer", "The user's ID, from list_users."),
			}, "task_id", "assignee_id"), assignTask),
	}
}

func listProjects(ctx context.Context, _ struct{}) (any, error) {
	return model.Query[models.Project]().OrderBy("name").Get(ctx)
}

type createProjectInput struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (in *createProjectInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.Name, rule.Required, rule.Max(255), model.Unique[models.Project]()),
	)
}

func createProject(ctx context.Context, in createProjectInput) (any, error) {
	return actions.CreateProject(ctx, in.Name, in.Description)
}

type listUsersInput struct {
	Search string `json:"search"`
}

func listUsers(ctx context.Context, in listUsersInput) (any, error) {
	query := model.Query[models.User]().OrderBy("name")
	if in.Search != "" {
		pattern := "%" + in.Search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}

	return query.Limit(50).Get(ctx)
}

type listTasksInput struct {
	ProjectID  int64             `json:"project_id"`
	AssigneeID int64             `json:"assignee_id"`
	Status     models.TaskStatus `json:"status"`
	Overdue    bool              `json:"overdue"`
}

func (in *listTasksInput) Rules() validation.Rules {
	return validation.For(in, rule.Field(&in.Status, rule.In(statuses...)))
}

func listTasks(ctx context.Context, in listTasksInput) (any, error) {
	return actions.ListTasks(ctx, actions.TaskFilters(in))
}

type createTaskInput struct {
	ProjectID   int64      `json:"project_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	DueOn       *date.Date `json:"due_on"`
	AssigneeID  *int64     `json:"assignee_id"`
}

func (in *createTaskInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.ProjectID, rule.Required, model.Exists[models.Project]()),
		rule.Field(&in.Title, rule.Required, rule.Max(255)),
		rule.Field(&in.AssigneeID, model.Exists[models.User]()),
	)
}

func createTask(ctx context.Context, in createTaskInput) (any, error) {
	return actions.CreateTask(ctx, actions.NewTask(in))
}

type updateTaskStatusInput struct {
	TaskID int64             `json:"task_id"`
	Status models.TaskStatus `json:"status"`
}

func (in *updateTaskStatusInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.TaskID, rule.Required),
		rule.Field(&in.Status, rule.Required, rule.In(statuses...)),
	)
}

func updateTaskStatus(ctx context.Context, in updateTaskStatusInput) (any, error) {
	task, err := model.Find[models.Task](ctx, in.TaskID)
	if err != nil {
		return nil, err
	}

	return task, actions.UpdateTaskStatus(ctx, &task, in.Status)
}

type assignTaskInput struct {
	TaskID     int64 `json:"task_id"`
	AssigneeID int64 `json:"assignee_id"`
}

func (in *assignTaskInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.TaskID, rule.Required),
		rule.Field(&in.AssigneeID, rule.Required, model.Exists[models.User]()),
	)
}

func assignTask(ctx context.Context, in assignTaskInput) (any, error) {
	task, err := model.Find[models.Task](ctx, in.TaskID)
	if err != nil {
		return nil, err
	}

	return task, actions.AssignTask(ctx, &task, in.AssigneeID)
}

// tool decodes and validates the model's JSON arguments into In before calling run...
func tool[In any](name, description string, parameters map[string]any, run func(context.Context, In) (any, error)) Tool {
	return Tool{
		Definition: llms.Tool{
			Type:     "function",
			Function: &llms.FunctionDefinition{Name: name, Description: description, Parameters: parameters},
		},
		Run: func(ctx context.Context, arguments string) (any, error) {
			var in In
			if arguments != "" {
				if err := json.Unmarshal([]byte(arguments), &in); err != nil {
					return nil, fmt.Errorf("invalid arguments: %w", err)
				}
			}

			if invalid, err := validation.Validate(ctx, &in); err != nil {
				return nil, err
			} else if len(invalid) > 0 {
				return map[string]any{"validation_errors": invalid}, nil
			}

			return run(ctx, in)
		},
	}
}

func schema(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	if required == nil {
		required = []string{}
	}

	return map[string]any{"type": "object", "properties": properties, "required": required}
}

func prop(kind, description string) map[string]any {
	return map[string]any{"type": kind, "description": description}
}

func enum(description string) map[string]any {
	return map[string]any{"type": "string", "enum": statuses, "description": description}
}

func isNotFound(err error) bool {
	_, ok := errors.AsType[*db.NotFoundError](err)

	return ok
}
