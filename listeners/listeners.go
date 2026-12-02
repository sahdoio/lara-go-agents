package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(SendWelcomeNotification),
	laravel.ListenQueued(QueueNotificationDelivery),
	laravel.Listen(NotifyAssigneeOfNewTask),
	laravel.Listen(NotifyAssigneeOfReassignedTask),
}
