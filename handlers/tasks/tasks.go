package tasks

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	ProjectID int64             `json:"project_id"`
	Status    models.TaskStatus `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.TaskTodo, models.TaskInProgress, models.TaskDone)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	tasks, err := actions.ListTasks(r, actions.TaskFilters{ProjectID: filters.ProjectID, Status: filters.Status})
	if err != nil {
		return web.Fail(err)
	}

	projects, err := model.Query[models.Project]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks":    tasks,
		"projects": projects,
		"filters":  filters,
		"today":    date.Today(r),
	})
}
