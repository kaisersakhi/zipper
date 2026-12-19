package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Unique()
		table.Boolean("admin").Default(false)
		table.ForeignID("invited_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()
	})
}
