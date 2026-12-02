package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

func ForNotification(notification models.Notification, user models.User) (mail.Mailable, error) {
	var body string
	if notification.Body != nil {
		body = *notification.Body
	}

	switch notification.Type {
	case models.NotificationWelcome:
		return Welcome{User: user, Message: body}, nil
	case models.NotificationTaskAssigned:
		return TaskAssigned{User: user, Message: body}, nil
	default:
		return nil, fmt.Errorf("no email for notification type %q", notification.Type)
	}
}
