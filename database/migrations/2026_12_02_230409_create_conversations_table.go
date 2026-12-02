package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConversationsTable(ctx context.Context) error {
	err := schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.String("role")
		table.Text("content")
		table.JSON("tools").Nullable()
		table.Timestamps()
	})
}
