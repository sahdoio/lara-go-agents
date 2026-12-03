package actions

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

	"app/models"
)

// Tool pairs the schema the model sees with the Go function that runs it.
// Every run validates the model's arguments and then calls an action...
type AssistantTool struct {
	Definition llms.Tool
	Run        func(ctx context.Context, arguments string) (any, error)
}

var taskStatuses = []models.TaskStatus{models.TaskTodo, models.TaskInProgress, models.TaskDone}

func AssistantTools() []AssistantTool {
	return []AssistantTool{
		tool("list_projects", "List every project with its ID. Call this to find a project's ID before creating or filtering tasks.",
			toolSchema(nil), toolListProjects),
		tool("create_project", "Create a project. Names are unique.",
			toolSchema(map[string]any{
				"name":        toolProp("string", "The project's name."),
				"description": toolProp("string", "Optional short description."),
			}, "name"), toolCreateProject),
		tool("list_users", "List the team members (ID, name, email) who can be assigned tasks. Optionally search by name or email.",
			toolSchema(map[string]any{
				"search": toolProp("string", "Optional part of a name or email, case-insensitive."),
			}), toolListUsers),
		tool("list_tasks", "List up to 50 tasks with their project, assignee, status and due date. All filters are optional and combine with AND.",
			toolSchema(map[string]any{
				"project_id":  toolProp("integer", "Only tasks in this project."),
				"assignee_id": toolProp("integer", "Only tasks assigned to this user."),
				"status":      toolStatusEnum("Only tasks with this status."),
				"overdue":     toolProp("boolean", "Only tasks that aren't done and whose due date has passed."),
			}), toolListTasks),
		tool("create_task", "Create a task in a project, optionally assigned and with a due date. The assignee gets an email.",
			toolSchema(map[string]any{
				"project_id":  toolProp("integer", "The project's ID, from list_projects."),
				"title":       toolProp("string", "A short title."),
				"description": toolProp("string", "Optional details."),
				"due_on":      toolProp("string", "Optional due date, as YYYY-MM-DD."),
				"assignee_id": toolProp("integer", "Optional user ID, from list_users."),
			}, "project_id", "title"), toolCreateTask),
		tool("update_task_status", "Change a task's status.",
			toolSchema(map[string]any{
				"task_id": toolProp("integer", "The task's ID."),
				"status":  toolStatusEnum("The new status."),
			}, "task_id", "status"), toolUpdateTaskStatus),
		tool("assign_task", "Assign a task to a user, replacing any current assignee. The assignee gets an email.",
			toolSchema(map[string]any{
				"task_id":     toolProp("integer", "The task's ID."),
				"assignee_id": toolProp("integer", "The user's ID, from list_users."),
			}, "task_id", "assignee_id"), toolAssignTask),
	}
}

func toolListProjects(ctx context.Context, _ struct{}) (any, error) {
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

func toolCreateProject(ctx context.Context, in createProjectInput) (any, error) {
	return CreateProject(ctx, in.Name, in.Description)
}

type listUsersInput struct {
	Search string `json:"search"`
}

func toolListUsers(ctx context.Context, in listUsersInput) (any, error) {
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
	return validation.For(in, rule.Field(&in.Status, rule.In(taskStatuses...)))
}

func toolListTasks(ctx context.Context, in listTasksInput) (any, error) {
	return ListTasks(ctx, TaskFilters(in))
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

func toolCreateTask(ctx context.Context, in createTaskInput) (any, error) {
	return CreateTask(ctx, NewTask(in))
}

type updateTaskStatusInput struct {
	TaskID int64             `json:"task_id"`
	Status models.TaskStatus `json:"status"`
}

func (in *updateTaskStatusInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.TaskID, rule.Required),
		rule.Field(&in.Status, rule.Required, rule.In(taskStatuses...)),
	)
}

func toolUpdateTaskStatus(ctx context.Context, in updateTaskStatusInput) (any, error) {
	task, err := model.Find[models.Task](ctx, in.TaskID)
	if err != nil {
		return nil, err
	}

	return task, UpdateTaskStatus(ctx, &task, in.Status)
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

func toolAssignTask(ctx context.Context, in assignTaskInput) (any, error) {
	task, err := model.Find[models.Task](ctx, in.TaskID)
	if err != nil {
		return nil, err
	}

	return task, AssignTask(ctx, &task, in.AssigneeID)
}

// tool decodes and validates the model's JSON arguments into In before calling run...
func tool[In any](name, description string, parameters map[string]any, run func(context.Context, In) (any, error)) AssistantTool {
	return AssistantTool{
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

func toolSchema(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	if required == nil {
		required = []string{}
	}

	return map[string]any{"type": "object", "properties": properties, "required": required}
}

func toolProp(kind, description string) map[string]any {
	return map[string]any{"type": kind, "description": description}
}

func toolStatusEnum(description string) map[string]any {
	return map[string]any{"type": "string", "enum": taskStatuses, "description": description}
}

func isNotFound(err error) bool {
	_, ok := errors.AsType[*db.NotFoundError](err)

	return ok
}
