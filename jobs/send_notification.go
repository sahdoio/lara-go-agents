package jobs

import (
	"context"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type SendNotification struct {
	NotificationID int64
	Channel        models.NotificationChannel
}

func (j SendNotification) ShouldQueue() bool {
	return j.Channel == models.ChannelMail
}

func (SendNotification) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}

func (j SendNotification) Handle(ctx context.Context) error {
	return actions.DeliverNotification(ctx, j.NotificationID)
}

func (j SendNotification) Failed(ctx context.Context, err error) error {
	return actions.MarkNotificationFailed(ctx, j.NotificationID, err)
}
