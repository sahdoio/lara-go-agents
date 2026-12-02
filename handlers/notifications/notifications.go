package notifications

import (
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Status models.NotificationStatus `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.NotificationPending, models.NotificationSent, models.NotificationFailed)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	notifications, err := model.Query[models.Notification]().
		With("user").
		When(filters.Status != "", func(q *model.Builder[models.Notification]) *model.Builder[models.Notification] {
			return q.Where("status", "=", filters.Status)
		}).
		OrderByDesc("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": notifications.Appends(url.Values{"status": {string(filters.Status)}}),
		"filters":       filters,
	})
}
