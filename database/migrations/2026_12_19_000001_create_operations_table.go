package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOperationsTable(ctx context.Context) error {
	return schema.Create(ctx, "operations", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.String("status").Index()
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

		table.Index("fields").Algorithm("gin")
	})
}
