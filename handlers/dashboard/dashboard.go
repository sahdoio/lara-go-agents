package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	userCount, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	latestUsers, err := model.Query[models.User]().OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	taskSummary, err := actions.SummarizeTasks(r)
	if err != nil {
		return web.Fail(err)
	}

	myTasks, err := actions.ListOpenTasksFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	recentNotifications, err := model.Query[models.Notification]().With("user").OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	failedNotifications, err := model.Query[models.Notification]().Where("status", "=", models.NotificationFailed).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	recentConversations, err := model.Query[models.Conversation]().
		Where("user_id", "=", user.ID).
		OrderByDesc("updated_at").
		Limit(4).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"userCount":           userCount,
		"latestUsers":         latestUsers,
		"taskSummary":         taskSummary,
		"myTasks":             myTasks,
		"recentNotifications": recentNotifications,
		"failedNotifications": failedNotifications,
		"recentConversations": recentConversations,
		"today":               date.Today(r),
	})
}
