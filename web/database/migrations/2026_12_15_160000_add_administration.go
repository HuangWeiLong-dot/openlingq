package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAdministrationToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
		table.Timestamp("suspended_at").Nullable()
		table.Timestamp("last_seen_at").Nullable()
	})
}

// createAdminEventsTable logs what administrators did to accounts. It keeps
// the account's email, so the log still reads after the account is deleted.
func createAdminEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "admin_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("admin_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("user_email")
		table.String("action").Length(32)
		table.Timestamp("created_at")

		table.Index("user_id")
		table.Index("created_at")
	})
}
