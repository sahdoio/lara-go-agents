package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/conversationmessages"
	"app/handlers/conversations"
	"app/handlers/dashboard"
	"app/handlers/notifications"
	"app/handlers/projects"
	"app/handlers/sessions"
	"app/handlers/tasks"
	"app/handlers/users"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Resource("users", routing.Resource{
			Index:   users.Index,
			Create:  users.Create,
			Store:   users.Store,
			Edit:    users.Edit,
			Update:  users.Update,
			Destroy: users.Destroy,
		})

		route.Resource("notifications", routing.Resource{
			Index: notifications.Index,
		})

		route.Resource("projects", routing.Resource{
			Index:   projects.Index,
			Create:  projects.Create,
			Store:   projects.Store,
			Edit:    projects.Edit,
			Update:  projects.Update,
			Destroy: projects.Destroy,
		})

		route.Resource("tasks", routing.Resource{
			Index: tasks.Index,
		})

		route.Resource("conversations", routing.Resource{
			Index: conversations.Index,
			Store: conversations.Store,
			Show:  conversations.Show,
		})

		route.Prefix("/conversations/{conversation}").Name("conversations.").Resource("messages", routing.Resource{
			Store: conversationmessages.Store,
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
