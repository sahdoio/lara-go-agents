package feature_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

func TestGuestsCannotSeeNotifications(t *testing.T) {
	client := tests.New(t)

	client.Get("/notifications").AssertRedirect("/login")
}

func TestNotificationsAreListedWithTheirUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Get("/notifications").
		AssertOK().
		AssertInertia("Notifications/Index").
		AssertProp("notifications.total", 1).
		AssertProp("notifications.data.0.type", "welcome").
		AssertProp("notifications.data.0.status", "sent").
		AssertProp("notifications.data.0.user.email", user.Email).
		AssertPropMissing("notifications.data.0.user.password")
}

func TestNotificationsCanBeFilteredByStatus(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	pending := client.Create(factories.User)
	failed := client.Create(factories.User)

	failedNotification := latestNotificationFor(t, client.Context(), failed.ID)
	require.NoError(t, actions.MarkNotificationFailed(client.Context(), failedNotification.ID, errors.New("mailbox full")))

	client.ActingAs(&pending).
		Get("/notifications?status=failed").
		AssertOK().
		AssertProp("filters.status", "failed").
		AssertProp("notifications.data.0.user.email", failed.Email).
		AssertProp("notifications.data.0.error", "mailbox full").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("notifications.data", 1)
		})
}

func TestAnUnknownStatusFilterShowsEverything(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.User)

	client.ActingAs(&user).
		Get("/notifications?status=bogus").
		AssertOK().
		AssertProp("filters.status", "").
		AssertProp("notifications.total", 2)
}
