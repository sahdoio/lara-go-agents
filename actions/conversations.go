package actions

import (
	"context"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateConversation opens a conversation titled after its first message...
func CreateConversation(ctx context.Context, user models.User, firstMessage string) (models.Conversation, error) {
	conversation := models.Conversation{UserID: user.ID, Title: titleFrom(firstMessage)}
	if err := model.Create(ctx, &conversation); err != nil {
		return models.Conversation{}, err
	}

	return conversation, nil
}

// AddMessage stores a message and moves the conversation to the top of the list.
// results holds what the tools returned while the agent wrote it, if any...
func AddMessage(ctx context.Context, conversation *models.Conversation, role models.MessageRole, content string, results []models.ToolResult) error {
	tools := make([]string, len(results))
	for i, result := range results {
		tools[i] = result.Name
	}

	if err := model.Create(ctx, &models.Message{
		ConversationID: conversation.ID,
		Role:           role,
		Content:        content,
		Tools:          db.JSON[[]string]{V: tools},
		ToolResults:    db.JSON[[]models.ToolResult]{V: results},
	}); err != nil {
		return err
	}

	return model.Update(ctx, conversation, db.Values{"updated_at": date.Now(ctx)})
}

func ConversationMessages(ctx context.Context, conversationID int64) ([]models.Message, error) {
	return model.Query[models.Message]().Where("conversation_id", "=", conversationID).OrderBy("id").Get(ctx)
}

func titleFrom(content string) string {
	if utf8.RuneCountInString(content) <= 60 {
		return content
	}

	return string([]rune(content)[:57]) + "..."
}
