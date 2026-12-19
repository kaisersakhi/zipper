package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPIKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "api_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("key_hash").Length(64).Unique()
		table.String("role")
		table.Timestamp("queue_checked_at").Nullable()
		table.Timestamps()

		table.Unique("project_id", "name")
	})
}
