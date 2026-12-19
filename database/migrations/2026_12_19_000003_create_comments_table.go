package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("operation_id").Constrained().CascadeOnDelete()
		table.String("author_role")
		table.String("kind")
		table.Text("body")
		table.String("status").Nullable()
		table.JSONB("proposed_schema").Nullable()
		table.Timestamps()
	})
}
