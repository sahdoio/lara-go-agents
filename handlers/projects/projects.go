package projects

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ProjectForm struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	project     models.Project
}

func (f *ProjectForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.Project]().Ignore(f.project)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func Index(r *web.Request) *web.Response {
	projects, err := model.Query[models.Project]().WithCount("tasks").OrderBy("name").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Index", inertia.Props{"projects": projects})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Projects/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProjectForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateProject(r, form.Name, form.Description); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project created.")

	return web.RedirectRoute("projects.index")
}

func Edit(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Edit", inertia.Props{"project": project})
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	form := ProjectForm{project: project}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateProject(r, &project, form.Name, form.Description); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project updated.")

	return web.RedirectRoute("projects.index")
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteProject(r, &project); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project deleted.")

	return web.RedirectRoute("projects.index")
}
