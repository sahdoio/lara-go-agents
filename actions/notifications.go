package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/ai/welcome"
	"app/mails"
	"app/models"
)

// RecordNotification stores a pending notification; its Created event queues the delivery.
// An empty body is written at delivery time instead (see notificationBody)...
func RecordNotification(ctx context.Context, user *models.User, kind models.NotificationType, channel models.NotificationChannel, body string) (models.Notification, error) {
	notification := models.Notification{
		UserID:  user.ID,
		Type:    kind,
		Channel: channel,
		Status:  models.NotificationPending,
	}
	if body != "" {
		notification.Body = &body
	}
	if err := model.Create(ctx, &notification); err != nil {
		return models.Notification{}, err
	}

	return notification, nil
}

func DeliverNotification(ctx context.Context, notificationID int64) error {
	notification, err := model.Find[models.Notification](ctx, notificationID)
	if err != nil {
		return err
	}
	if notification.Status == models.NotificationSent {
		return nil
	}

	user, err := model.Find[models.User](ctx, notification.UserID)
	if err != nil {
		return err
	}

	if notification.Body == nil {
		body := notificationBody(ctx, notification, user)
		if err := model.Update(ctx, &notification, db.Values{"body": body}); err != nil {
			return err
		}
	}

	mailable, err := mails.ForNotification(notification, user)
	if err != nil {
		return err
	}

	if err := mail.To(user).Send(ctx, mailable); err != nil {
		return err
	}

	return model.Update(ctx, &notification, db.Values{
		"status":  models.NotificationSent,
		"sent_at": date.Now(ctx),
		"error":   nil,
	})
}

func MarkNotificationFailed(ctx context.Context, notificationID int64, cause error) error {
	notification, err := model.Find[models.Notification](ctx, notificationID)
	if err != nil {
		return err
	}

	return model.Update(ctx, &notification, db.Values{
		"status": models.NotificationFailed,
		"error":  cause.Error(),
	})
}

// notificationBody is written once and stored, so queue retries resend the same text...
func notificationBody(ctx context.Context, notification models.Notification, user models.User) string {
	switch notification.Type {
	case models.NotificationWelcome:
		return welcome.Write(ctx, user)
	default:
		return ""
	}
}
