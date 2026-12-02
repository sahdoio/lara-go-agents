package listeners

import (
	"go.laravel.com/model"

	"app/jobs"
	"app/models"
)

func QueueNotificationDelivery(e model.Created[models.Notification]) jobs.SendNotification {
	return jobs.SendNotification{NotificationID: e.Model.ID, Channel: e.Model.Channel}
}
