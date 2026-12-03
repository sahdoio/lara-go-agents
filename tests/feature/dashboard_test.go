package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestTheDashboardShowsUserStats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(2, factories.User)

	client.ActingAs(&user).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("userCount", 3).
		AssertProp("auth.user.email", user.Email).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("latestUsers", 3)
		})
}

func TestTheDashboardSummarizesTasksAndShowsMyOpenTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	yesterday := date.Today(client.Context()).AddDays(-1)

	client.Create(factories.Task, func(task *models.Task) {
		task.Title = "Fix footer"
		task.AssigneeID = &user.ID
		task.DueOn = &yesterday
	})
	client.Create(factories.Task, func(task *models.Task) {
		task.AssigneeID = &user.ID
		task.Status = models.TaskDone
	})
	client.Create(factories.Task, func(task *models.Task) { task.Status = models.TaskInProgress })

	client.ActingAs(&user).
		Get("/dashboard").
		AssertOK().
		AssertProp("taskSummary.todo", 1).
		AssertProp("taskSummary.in_progress", 1).
		AssertProp("taskSummary.done", 1).
		AssertProp("taskSummary.overdue", 1).
		AssertProp("myTasks.0.title", "Fix footer").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("myTasks", 1)
		})
}
