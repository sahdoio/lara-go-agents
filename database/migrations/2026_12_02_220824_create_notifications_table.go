package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("channel")
		table.String("status").Index()
		table.Text("error").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamps()
	})
}
