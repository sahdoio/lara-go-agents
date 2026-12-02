package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	userCount, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	latestUsers, err := model.Query[models.User]().OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"userCount":   userCount,
		"latestUsers": latestUsers,
	})
}
