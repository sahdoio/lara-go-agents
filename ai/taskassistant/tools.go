package taskassistant

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
	"app/ai"
	"app/models"
)

var taskStatuses = []models.TaskStatus{models.TaskTodo, models.TaskInProgress, models.TaskDone}

// Tools are the assistant's abilities. Arguments that point at records take a name
// ("Website", "Grace", "Rotate keys") as well as an ID, because small models guess IDs
// instead of looking them up; user is who "me" means...
func Tools(user models.User) []ai.Tool {
	people := usersNamed(user)

	return []ai.Tool{
		ai.NewTool("list_projects", "List every project.",
			ai.Schema(nil), listProjects),
		ai.NewTool("create_project", "Create a project. Names are unique.",
			ai.Schema(map[string]any{
				"name":        ai.Prop("string", "The project's name."),
				"description": ai.Prop("string", "Optional short description."),
			}, "name"), createProject),
		ai.NewTool("list_users", "List the team members who can be assigned tasks. Optionally search by name or email.",
			ai.Schema(map[string]any{
				"search": ai.Prop("string", "Optional part of a name or email, case-insensitive."),
			}), listUsers),
		ai.NewTool("list_tasks", "List up to 50 tasks of the whole team with their project, assignee, status and due date. Every filter is optional: set only the ones the user asked for and leave the others empty.",
			ai.Schema(map[string]any{
				"project":  ai.Prop("string", `Only tasks in this project: its name, such as "Website".`),
				"assignee": ai.Prop("string", `Only tasks assigned to this person (name or email). Use "me" only when the user asks for their own tasks ("my tasks"); leave it empty when they ask for all tasks.`),
				"status":   ai.Enum("Only tasks with this status.", taskStatuses),
				"overdue":  ai.Prop("boolean", "Only tasks that aren't done and whose due date has passed."),
			}), listTasks).
			WithLookup("project", projectsNamed).
			WithLookup("assignee", people),
		ai.NewTool("create_task", "Create a task in a project, optionally assigned and with a due date. The assignee gets an email.",
			ai.Schema(map[string]any{
				"project":     ai.Prop("string", `The project's name, such as "Website".`),
				"title":       ai.Prop("string", "A short title."),
				"description": ai.Prop("string", "Optional details."),
				"due_on":      ai.Prop("string", "Optional due date, as YYYY-MM-DD."),
				"assignee":    ai.Prop("string", `Optional person to assign: their name or email, or "me".`),
			}, "project", "title"), createTask).
			WithLookup("project", projectsNamed).
			WithLookup("assignee", people),
		ai.NewTool("update_task_status", "Change a task's status.",
			ai.Schema(map[string]any{
				"task":   ai.Prop("string", "The task's title (or its ID)."),
				"status": ai.Enum("The new status.", taskStatuses),
			}, "task", "status"), updateTaskStatus).
			WithLookup("task", tasksTitled),
		ai.NewTool("assign_task", "Assign a task to a person, replacing any current assignee. The assignee gets an email.",
			ai.Schema(map[string]any{
				"task":     ai.Prop("string", "The task's title (or its ID)."),
				"assignee": ai.Prop("string", `The person: their name or email, or "me".`),
			}, "task", "assignee"), assignTask).
			WithLookup("task", tasksTitled).
			WithLookup("assignee", people),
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
	ProjectID  int64             `json:"project"`
	AssigneeID int64             `json:"assignee"`
	Status     models.TaskStatus `json:"status"`
	Overdue    bool              `json:"overdue"`
}

func (in *listTasksInput) Rules() validation.Rules {
	return validation.For(in, rule.Field(&in.Status, rule.In(taskStatuses...)))
}

func listTasks(ctx context.Context, in listTasksInput) (any, error) {
	return actions.ListTasks(ctx, actions.TaskFilters(in))
}

type createTaskInput struct {
	ProjectID   int64      `json:"project"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	DueOn       *date.Date `json:"due_on"`
	AssigneeID  *int64     `json:"assignee"`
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
	TaskID int64             `json:"task"`
	Status models.TaskStatus `json:"status"`
}

func (in *updateTaskStatusInput) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.TaskID, rule.Required),
		rule.Field(&in.Status, rule.Required, rule.In(taskStatuses...)),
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
	TaskID     int64 `json:"task"`
	AssigneeID int64 `json:"assignee"`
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

// projectsNamed resolves a project name the model sent in place of its ID: an exact
// match (ignoring case) wins, otherwise every project whose name contains it...
func projectsNamed(ctx context.Context, name string) ([]ai.Match, error) {
	projects, err := model.Query[models.Project]().WhereLike("name", name, false).Get(ctx)
	if err == nil && len(projects) == 0 {
		projects, err = model.Query[models.Project]().WhereLike("name", "%"+name+"%", false).OrderBy("name").Limit(5).Get(ctx)
	}
	if err != nil {
		return nil, err
	}

	matches := make([]ai.Match, len(projects))
	for i, project := range projects {
		matches[i] = ai.Match{ID: project.ID, Label: project.Name}
	}

	return matches, nil
}

// me are the words a user writes for themselves...
var me = map[string]bool{"me": true, "my": true, "mine": true, "myself": true, "i": true, "eu": true, "mim": true, "meu": true, "minha": true, "minhas": true, "meus": true}

// usersNamed resolves a person's name or email the model sent in place of their ID,
// and "me" to user...
func usersNamed(user models.User) ai.Lookup {
	return func(ctx context.Context, name string) ([]ai.Match, error) {
		if me[strings.ToLower(name)] {
			return []ai.Match{{ID: user.ID, Label: user.Name}}, nil
		}

		users, err := model.Query[models.User]().
			WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
				return q.WhereLike("name", name, false).OrWhereLike("email", name, false)
			}).
			Get(ctx)
		if err == nil && len(users) == 0 {
			pattern := "%" + name + "%"
			users, err = model.Query[models.User]().
				WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
					return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
				}).
				OrderBy("name").
				Limit(5).
				Get(ctx)
		}
		if err != nil {
			return nil, err
		}

		matches := make([]ai.Match, len(users))
		for i, user := range users {
			matches[i] = ai.Match{ID: user.ID, Label: user.Name}
		}

		return matches, nil
	}
}

// tasksTitled resolves a task title the model sent in place of its ID...
func tasksTitled(ctx context.Context, title string) ([]ai.Match, error) {
	tasks, err := model.Query[models.Task]().WhereLike("title", title, false).Get(ctx)
	if err == nil && len(tasks) == 0 {
		tasks, err = model.Query[models.Task]().WhereLike("title", "%"+title+"%", false).OrderBy("id").Limit(5).Get(ctx)
	}
	if err != nil {
		return nil, err
	}

	matches := make([]ai.Match, len(tasks))
	for i, task := range tasks {
		matches[i] = ai.Match{ID: task.ID, Label: task.Title}
	}

	return matches, nil
}
