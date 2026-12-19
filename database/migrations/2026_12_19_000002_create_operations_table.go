package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOperationsTable(ctx context.Context) error {
	return schema.Create(ctx, "operations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("key")
		table.String("status")
		table.String("method").Nullable()
		table.String("path").Nullable()
		table.String("summary")
		table.Text("context")
		table.JSONB("request_schema").Nullable()
		table.JSONB("response_schema").Nullable()
		table.JSONB("example_response").Nullable()
		table.JSONB("fields")
		table.String("source")
		table.Timestamps()

		table.Unique("project_id", "key")
		table.Index("project_id", "status")
		table.Index("fields").Algorithm("gin")
	})
}
