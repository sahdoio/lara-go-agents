package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotManageProjects(t *testing.T) {
	client := tests.New(t)
	project := client.Create(factories.Project)
	member := fmt.Sprintf("/projects/%d", project.ID)

	client.Get("/projects").AssertRedirect("/login")
	client.Get("/projects/create").AssertRedirect("/login")
	client.Post("/projects", nil).AssertRedirect("/login")
	client.Get(member + "/edit").AssertRedirect("/login")
	client.Put(member, nil).AssertRedirect("/login")
	client.Delete(member).AssertRedirect("/login")

	client.AssertModelExists(&project)
}

func TestProjectsAreListedWithTheirTaskCount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	website := client.Create(factories.Project, func(p *models.Project) { p.Name = "Website" })
	client.Create(factories.Project, func(p *models.Project) { p.Name = "Infra" })
	client.CreateMany(2, factories.Task.For("project", website))

	client.ActingAs(&user).
		Get("/projects").
		AssertOK().
		AssertInertia("Projects/Index").
		AssertProp("projects.total", 2).
		AssertProp("projects.data.0.name", "Infra").
		AssertProp("projects.data.0.tasks_count", 0).
		AssertProp("projects.data.1.name", "Website").
		AssertProp("projects.data.1.tasks_count", 2)
}

func TestProjectsCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/projects/create").AssertOK().AssertInertia("Projects/Create")

	client.ActingAs(&user).
		Post("/projects", url.Values{"name": {"Mobile"}, "description": {"The iOS and Android apps."}}).
		AssertRedirect("/projects")

	created, err := model.Query[models.Project]().Where("name", "=", "Mobile").First(client.Context())
	require.NoError(t, err)
	require.NotNil(t, created.Description)
	assert.Equal(t, "The iOS and Android apps.", *created.Description)
}

func TestCreatingAProjectValidatesTheInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Project, func(p *models.Project) { p.Name = "Website" })

	client.ActingAs(&user).
		From("/projects/create").
		Post("/projects", url.Values{"name": {"Website"}}).
		AssertInvalid("name")

	client.ActingAs(&user).
		From("/projects/create").
		Post("/projects", url.Values{"name": {""}}).
		AssertInvalid("name")

	client.AssertDatabaseCount("projects", 1)
}

func TestProjectsCanBeUpdatedKeepingTheirOwnName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project, func(p *models.Project) { p.Name = "Website" })
	member := fmt.Sprintf("/projects/%d", project.ID)

	client.ActingAs(&user).Get(member+"/edit").AssertOK().AssertInertia("Projects/Edit").AssertProp("project.name", "Website")

	client.ActingAs(&user).
		Put(member, url.Values{"name": {"Website"}, "description": {"Marketing site."}}).
		AssertRedirect("/projects")

	updated, err := model.Find[models.Project](client.Context(), project.ID)
	require.NoError(t, err)
	require.NotNil(t, updated.Description)
	assert.Equal(t, "Marketing site.", *updated.Description)
}

func TestDeletingAProjectDeletesItsTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project)
	task := client.Create(factories.Task.For("project", project))

	client.ActingAs(&user).Delete(fmt.Sprintf("/projects/%d", project.ID)).AssertRedirect("/projects")

	client.AssertModelMissing(&project)
	client.AssertModelMissing(&task)
}
