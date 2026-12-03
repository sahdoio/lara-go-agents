package actions

import (
	"context"
	"errors"
	"log/slog"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const unreachableReply = "I couldn't reach the AI model right now. If you use Ollama, check that it's running (`ollama serve`) and try again."

const notConfiguredReply = "The assistant isn't configured yet: set AI_PROVIDER in .env (ollama, groq or anthropic) and restart the app."

func StartConversation(ctx context.Context, user models.User, content string) (models.Conversation, error) {
	conversation := models.Conversation{UserID: user.ID, Title: titleFrom(content)}
	if err := model.Create(ctx, &conversation); err != nil {
		return models.Conversation{}, err
	}

	return conversation, SendMessage(ctx, user, conversation, content)
}

// Send stores the user's message, runs the agent on the whole conversation, and stores its reply...
func SendMessage(ctx context.Context, user models.User, conversation models.Conversation, content string) error {
	if err := model.Create(ctx, &models.Message{ConversationID: conversation.ID, Role: models.RoleUser, Content: content}); err != nil {
		return err
	}

	history, err := model.Query[models.Message]().Where("conversation_id", "=", conversation.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	reply, err := RunAssistant(ctx, services.From(ctx).LLM, user, history)
	if errors.Is(err, ErrAssistantNotConfigured) {
		reply = AssistantReply{Text: notConfiguredReply}
	} else if err != nil {
		// The model is unreachable (e.g. Ollama isn't running): answer instead of failing the request.
		slog.WarnContext(ctx, "The assistant couldn't reach the LLM.", "conversation", conversation.ID, "error", err)
		reply = AssistantReply{Text: unreachableReply}
	}

	if err := model.Create(ctx, &models.Message{
		ConversationID: conversation.ID,
		Role:           models.RoleAssistant,
		Content:        reply.Text,
		Tools:          db.JSON[[]string]{V: reply.Tools},
	}); err != nil {
		return err
	}

	return model.Update(ctx, &conversation, db.Values{"updated_at": date.Now(ctx)})
}

func titleFrom(content string) string {
	if utf8.RuneCountInString(content) <= 60 {
		return content
	}

	return string([]rune(content)[:57]) + "..."
}
