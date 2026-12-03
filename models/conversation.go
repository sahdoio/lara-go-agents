package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
)

type Conversation struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Messages []Message `json:"messages,omitzero" model:"has_many"`
}

type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
)

type Message struct {
	ID             int64                 `json:"id"`
	ConversationID int64                 `json:"conversation_id"`
	Role           MessageRole           `json:"role"`
	Content        string                `json:"content"`
	Tools          db.JSON[[]string]     `json:"tools"`
	ToolResults    db.JSON[[]ToolResult] `json:"tool_results"`
	CreatedAt      time.Time             `json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
}

// ToolResult is what a tool returned to the model, kept so the chat can show the real data
// instead of relying on the model to repeat it...
type ToolResult struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
	Result    json.RawMessage `json:"result"`
}

// ViewConversation hides other users' conversations as if they didn't exist...
func ViewConversation(conversation *Conversation) auth.Ability[User] {
	return func(user *User) error {
		if user.ID != conversation.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
