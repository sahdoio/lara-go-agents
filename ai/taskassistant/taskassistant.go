// Package taskassistant is the agent behind the Assistant screen: it manages
// projects and tasks by calling the app's actions through its tools.
package taskassistant

import (
	"context"
	"errors"
	"log/slog"

	"app/actions"
	"app/ai"
	"app/models"
	"app/services"
)

const notConfiguredReply = "The assistant isn't configured yet: set AI_PROVIDER in .env (ollama, groq or anthropic) and restart the app."

const unreachableReply = "I couldn't reach the AI model right now. If you use Ollama, check that it's running (`ollama serve`) and try again."

func StartConversation(ctx context.Context, user models.User, content string) (models.Conversation, error) {
	conversation, err := actions.CreateConversation(ctx, user, content)
	if err != nil {
		return models.Conversation{}, err
	}

	return conversation, Send(ctx, user, &conversation, content)
}

// Send stores the user's message, runs the agent on the whole conversation, and stores its reply...
func Send(ctx context.Context, user models.User, conversation *models.Conversation, content string) error {
	if err := actions.AddMessage(ctx, conversation, models.RoleUser, content, nil); err != nil {
		return err
	}

	history, err := actions.ConversationMessages(ctx, conversation.ID)
	if err != nil {
		return err
	}

	ctx, span := ai.StartAgent(ctx, "taskassistant")
	defer span.End()

	reply, err := ai.Run(ctx, services.From(ctx).LLM, systemPrompt(ctx, user), history, Tools(user))
	if errors.Is(err, ai.ErrNotConfigured) {
		reply = ai.Reply{Text: notConfiguredReply}
	} else if err != nil {
		// The model is unreachable (e.g. Ollama isn't running): answer instead of failing the request...
		slog.WarnContext(ctx, "The task assistant couldn't reach the LLM.", "conversation", conversation.ID, "error", err)
		reply = ai.Reply{Text: unreachableReply}
	}

	return actions.AddMessage(ctx, conversation, models.RoleAssistant, reply.Text, reply.Results)
}
