package conversationmessages

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/ai/taskassistant"
	"app/handlers/conversations"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewConversation(&conversation)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[conversations.NewMessage]()
	if err != nil {
		return web.Fail(err)
	}

	if err := taskassistant.Send(r, *models.CurrentUser(r), &conversation, form.Content); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("conversations.show", "conversation", conversation.ID)
}
