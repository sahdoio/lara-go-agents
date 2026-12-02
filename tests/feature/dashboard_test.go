package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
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
