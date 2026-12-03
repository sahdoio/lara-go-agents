package conversations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/ai/taskassistant"
	"app/models"
)

type NewMessage struct {
	Content string `json:"content"`
}

func (f *NewMessage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Content, rule.Required, rule.Max(4000)))
}

func Index(r *web.Request) *web.Response {
	conversations, err := conversationsOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Conversations/Index", inertia.Props{
		"conversations": conversations,
		"conversation":  nil,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewMessage]()
	if err != nil {
		return web.Fail(err)
	}

	conversation, err := taskassistant.StartConversation(r, *models.CurrentUser(r), form.Content)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("conversations.show", "conversation", conversation.ID)
}

func Show(r *web.Request) *web.Response {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewConversation(&conversation)); err != nil {
		return web.Fail(err)
	}

	conversation.Messages, err = model.Query[models.Message]().Where("conversation_id", "=", conversation.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	conversations, err := conversationsOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Conversations/Index", inertia.Props{
		"conversations": conversations,
		"conversation":  conversation,
	})
}

func conversationsOf(r *web.Request) ([]models.Conversation, error) {
	return model.Query[models.Conversation]().
		Where("user_id", "=", models.CurrentUser(r).ID).
		OrderByDesc("updated_at").
		Limit(30).
		Get(r)
}
