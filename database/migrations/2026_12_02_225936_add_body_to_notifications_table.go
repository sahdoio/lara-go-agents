package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addBodyToNotificationsTable(ctx context.Context) error {
	return schema.Alter(ctx, "notifications", func(table *schema.Blueprint) {
		table.Text("body").Nullable()
	})
}
