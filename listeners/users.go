package listeners

import (
	"context"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func SendWelcomeNotification(ctx context.Context, e model.Created[models.User]) error {
	_, err := actions.RecordNotification(ctx, &e.Model, models.NotificationWelcome, models.ChannelMail, "")

	return err
}
