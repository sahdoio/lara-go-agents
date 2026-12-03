package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addToolResultsToMessagesTable(ctx context.Context) error {
	return schema.Alter(ctx, "messages", func(table *schema.Blueprint) {
		table.JSON("tool_results").Nullable()
	})
}
