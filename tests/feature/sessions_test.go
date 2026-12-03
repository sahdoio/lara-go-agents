package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestRepeatedFailedLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	attempt := url.Values{"email": {user.Email}, "password": {"wrong-password"}}

	for range 5 {
		client.From("/login").Post("/login", attempt).AssertInvalid("email")
	}

	client.From("/login").
		Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()
}

func TestLoggedInUsersAreSentFromLoginToTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestTheHomePageGoesToLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/").AssertRedirect("/login")
	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}
