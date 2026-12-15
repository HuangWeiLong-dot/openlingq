package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDiscordToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("discord_id").Nullable().Unique()
		table.String("discord_username").Nullable()
	})
}
