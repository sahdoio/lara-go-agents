package feature_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestGuestsCannotSeeTasks(t *testing.T) {
	client := tests.New(t)

	client.Get("/tasks").AssertRedirect("/login")
}

func TestTasksAreListedAndFilteredByProjectAndStatus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	website := client.Create(factories.Project, func(p *models.Project) { p.Name = "Website" })
	infra := client.Create(factories.Project, func(p *models.Project) { p.Name = "Infra" })
	client.Create(factories.Task.For("project", website), func(task *models.Task) { task.Title = "Fix footer" })
	client.Create(factories.Task.For("project", website), func(task *models.Task) {
		task.Title = "Ship landing page"
		task.Status = models.TaskDone
	})
	client.Create(factories.Task.For("project", infra), func(task *models.Task) { task.Title = "Rotate keys" })

	client.ActingAs(&user).
		Get("/tasks").
		AssertOK().
		AssertInertia("Tasks/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks", 3)
			props.Count("projects", 2)
		})

	client.ActingAs(&user).
		Get("/tasks?status=todo&project_id="+strconv.FormatInt(website.ID, 10)).
		AssertOK().
		AssertProp("tasks.0.title", "Fix footer").
		AssertProp("tasks.0.project.name", "Website").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("tasks", 1)
		})
}

func TestCreatingAnAssignedTaskEmailsTheAssignee(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	grace := client.Create(factories.User, func(u *models.User) { u.Name = "Grace Hopper" })
	project := client.Create(factories.Project, func(p *models.Project) { p.Name = "Infra" })

	task, err := actions.CreateTask(client.Context(), actions.NewTask{
		ProjectID:  project.ID,
		Title:      "Rotate keys",
		AssigneeID: &grace.ID,
	})
	require.NoError(t, err)

	notification := latestNotificationFor(t, client.Context(), grace.ID)
	assert.Equal(t, models.NotificationTaskAssigned, notification.Type)
	assert.Equal(t, models.NotificationSent, notification.Status)
	emails.AssertSent(func(m mails.TaskAssigned, email *mail.Email) bool {
		return m.User.ID == grace.ID && email.HasTo(grace.Email) && strings.Contains(email.HTML, task.Title)
	})
}

func TestReassigningATaskEmailsTheNewAssignee(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	alan := client.Create(factories.User)
	task := client.Create(factories.Task)

	require.NoError(t, actions.AssignTask(client.Context(), &task, alan.ID))

	assert.Equal(t, models.NotificationTaskAssigned, latestNotificationFor(t, client.Context(), alan.ID).Type)
	emails.AssertSent(func(m mails.TaskAssigned, _ *mail.Email) bool { return m.User.ID == alan.ID })
}

func TestChangingOnlyTheStatusDoesNotNotifyAnyone(t *testing.T) {
	client := tests.New(t)
	alan := client.Create(factories.User)
	task := client.Create(factories.Task, func(task *models.Task) { task.AssigneeID = &alan.ID })
	before := countNotifications(t, client, alan.ID)

	require.NoError(t, actions.UpdateTaskStatus(client.Context(), &task, models.TaskDone))

	assert.Equal(t, before, countNotifications(t, client, alan.ID))
}

func TestOverdueTasksExcludeDoneAndFutureOnes(t *testing.T) {
	client := tests.New(t)
	today := date.Today(client.Context())
	yesterday := today.AddDays(-1)
	tomorrow := today.AddDays(1)
	client.Create(factories.Task, func(task *models.Task) { task.Title = "Late"; task.DueOn = &yesterday })
	client.Create(factories.Task, func(task *models.Task) {
		task.Title = "Late but done"
		task.DueOn = &yesterday
		task.Status = models.TaskDone
	})
	client.Create(factories.Task, func(task *models.Task) { task.Title = "Upcoming"; task.DueOn = &tomorrow })

	tasks, err := actions.ListTasks(client.Context(), actions.TaskFilters{Overdue: true})
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	assert.Equal(t, "Late", tasks[0].Title)
}

func countNotifications(t *testing.T, client interface{ Context() context.Context }, userID int64) int {
	t.Helper()

	count, err := model.Query[models.Notification]().Where("user_id", "=", userID).Count(client.Context())
	require.NoError(t, err)

	return count
}
