package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.ForeignID("assignee_id").Nullable().References("users").NullOnDelete()
		table.String("title")
		table.Text("description").Nullable()
		table.String("status").Index()
		table.Date("due_on").Nullable()
		table.Timestamps()
	})
}
