package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCannotManageUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	member := fmt.Sprintf("/users/%d", user.ID)

	client.Get("/users").AssertRedirect("/login")
	client.Get("/users/create").AssertRedirect("/login")
	client.Post("/users", nil).AssertRedirect("/login")
	client.Get(member + "/edit").AssertRedirect("/login")
	client.Put(member, nil).AssertRedirect("/login")
	client.Delete(member).AssertRedirect("/login")

	client.AssertModelExists(&user)
}

func TestUsersAreListedWithoutPasswords(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(11, factories.User)

	client.ActingAs(&user).
		Get("/users").
		AssertOK().
		AssertInertia("Users/Index").
		AssertProp("users.total", 12).
		AssertPropMissing("users.data.0.password").
		AssertPropMissing("users.data.0.remember_token").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("users.data", 10)
		})
}

func TestTheCreateFormRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/users/create").AssertOK().AssertInertia("Users/Create")
}

func TestUsersCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/users", url.Values{
			"name":                  {"Ada Lovelace"},
			"email":                 {"Ada@Example.com"},
			"password":              {"secret-password"},
			"password_confirmation": {"secret-password"},
		}).
		AssertRedirect("/users")

	created, err := model.Query[models.User]().Where("email", "=", "ada@example.com").First(client.Context())
	require.NoError(t, err)
	assert.Equal(t, "Ada Lovelace", created.Name)
	assert.True(t, hash.Check("secret-password", created.Password), "expected the password to be hashed and stored")
}

func TestCreatingAUserValidatesTheInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/users/create").
		Post("/users", url.Values{
			"name":                  {""},
			"email":                 {user.Email},
			"password":              {"short"},
			"password_confirmation": {"different"},
		}).
		AssertInvalid("name", "email", "password")

	client.AssertDatabaseCount("users", 1)
}

func TestTheEditFormShowsTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		Get(fmt.Sprintf("/users/%d/edit", other.ID)).
		AssertOK().
		AssertInertia("Users/Edit").
		AssertProp("user.email", other.Email)
}

func TestUpdatingKeepsThePasswordWhenLeftBlank(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		Put(fmt.Sprintf("/users/%d", other.ID), url.Values{
			"name":                  {"Renamed"},
			"email":                 {other.Email},
			"password":              {""},
			"password_confirmation": {""},
		}).
		AssertRedirect("/users")

	updated, err := model.Find[models.User](client.Context(), other.ID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", updated.Name)
	assert.True(t, hash.Check("password", updated.Password), "expected the password to stay the same")
}

func TestUpdatingCanChangeThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		Put(fmt.Sprintf("/users/%d", other.ID), url.Values{
			"name":                  {other.Name},
			"email":                 {other.Email},
			"password":              {"brand-new-password"},
			"password_confirmation": {"brand-new-password"},
		}).
		AssertRedirect("/users")

	updated, err := model.Find[models.User](client.Context(), other.ID)
	require.NoError(t, err)
	assert.True(t, hash.Check("brand-new-password", updated.Password), "expected the new password to be stored")
}

func TestUpdatingRejectsAnotherUsersEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		From(fmt.Sprintf("/users/%d/edit", other.ID)).
		Put(fmt.Sprintf("/users/%d", other.ID), url.Values{
			"name":  {other.Name},
			"email": {user.Email},
		}).
		AssertInvalid("email")
}

func TestUsersCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).Delete(fmt.Sprintf("/users/%d", other.ID)).AssertRedirect("/users")

	client.AssertModelMissing(&other)
}

func TestUsersCannotDeleteThemselves(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Delete(fmt.Sprintf("/users/%d", user.ID)).AssertForbidden()

	client.AssertModelExists(&user)
}
