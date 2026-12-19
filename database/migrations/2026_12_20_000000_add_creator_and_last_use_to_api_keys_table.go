package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCreatorAndLastUseToAPIKeysTable(ctx context.Context) error {
	return schema.Alter(ctx, "api_keys", func(table *schema.Blueprint) {
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("last_used_at").Nullable()
	})
}
