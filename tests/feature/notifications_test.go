package feature_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"github.com/tmc/langchaingo/llms/fake"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func TestCreatingAUserSendsAWelcomeEmailAndRecordsIt(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	emails := mailtest.New(client)

	client.ActingAs(&admin).
		Post("/users", url.Values{
			"name":                  {"Ada Lovelace"},
			"email":                 {"ada@example.com"},
			"password":              {"secret-password"},
			"password_confirmation": {"secret-password"},
		}).
		AssertRedirect("/users")

	ada, err := model.Query[models.User]().Where("email", "=", "ada@example.com").First(client.Context())
	require.NoError(t, err)

	emails.AssertSent(func(m mails.Welcome, email *mail.Email) bool {
		return m.User.ID == ada.ID &&
			email.HasTo("ada@example.com") &&
			strings.Contains(email.HTML, "Welcome, Ada Lovelace!")
	})

	notification := latestNotificationFor(t, client.Context(), ada.ID)
	assert.Equal(t, models.NotificationWelcome, notification.Type)
	assert.Equal(t, models.ChannelMail, notification.Channel)
	assert.Equal(t, models.NotificationSent, notification.Status)
	assert.NotNil(t, notification.SentAt)
}

func TestTheWelcomeEmailIsQueuedWhileTheNotificationIsPending(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	user := client.Create(factories.User)

	notification := latestNotificationFor(t, client.Context(), user.ID)
	assert.Equal(t, models.NotificationPending, notification.Status)

	queued.AssertPushed(func(job queuetest.Job[jobs.SendNotification]) bool {
		return job.Job.NotificationID == notification.ID
	})
}

func TestAFailedWelcomeEmailMarksTheNotificationFailed(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)
	notification := latestNotificationFor(t, client.Context(), user.ID)

	job := jobs.SendNotification{NotificationID: notification.ID, Channel: models.ChannelMail}
	require.NoError(t, job.Failed(client.Context(), errors.New("mailbox unavailable")))

	client.AssertDatabaseHas("notifications", db.Values{
		"id":     notification.ID,
		"status": string(models.NotificationFailed),
		"error":  "mailbox unavailable",
	})
}

func latestNotificationFor(t *testing.T, ctx context.Context, userID int64) models.Notification {
	t.Helper()

	notification, err := model.Query[models.Notification]().Where("user_id", "=", userID).OrderByDesc("id").First(ctx)
	require.NoError(t, err)

	return notification
}

func TestTheSendNotificationJobDeliversOnlyOnce(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)
	user := client.Create(factories.User)
	notification := latestNotificationFor(t, client.Context(), user.ID)
	emails := mailtest.New(client)

	job := jobs.SendNotification{NotificationID: notification.ID, Channel: models.ChannelMail}
	client.Attempt(job).AssertSucceeded()
	client.Attempt(job).AssertSucceeded()

	emails.AssertSentTimes[mails.Welcome](1)
	client.AssertDatabaseHas("notifications", db.Values{
		"id":     notification.ID,
		"status": string(models.NotificationSent),
	})
}

func TestTheWelcomeMessageIsWrittenByTheLLMAndStored(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).LLM = fake.NewFakeLLM([]string{"Great to have you here, Ada."})
	emails := mailtest.New(client)

	ada := client.Create(factories.User, func(u *models.User) { u.Name = "Ada Lovelace" })

	notification := latestNotificationFor(t, client.Context(), ada.ID)
	require.NotNil(t, notification.Body)
	assert.Equal(t, "Great to have you here, Ada.", *notification.Body)

	emails.AssertSent(func(m mails.Welcome, email *mail.Email) bool {
		return strings.Contains(email.HTML, "Great to have you here, Ada.")
	})
}

func TestTheWelcomeMessageFallsBackWithoutAnLLM(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	notification := latestNotificationFor(t, client.Context(), user.ID)
	require.NotNil(t, notification.Body)
	assert.Contains(t, *notification.Body, "glad to have you on board")
}
