package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

type EditUser struct {
	Name     string  `json:"name"`
	Email    string  `json:"email" transform:"lowercase"`
	Password *string `json:"password"`
	user     models.User
}

func (f *EditUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
		rule.Field(&f.Password, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderByDesc("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": users})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Users/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.CreateUser(r, form.Name, form.Email, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User created.")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{"user": user})
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form := EditUser{user: user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateUser(r, &user, form.Name, form.Email, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User updated.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteUser(&user)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteUser(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User deleted.")

	return web.RedirectRoute("users.index")
}
