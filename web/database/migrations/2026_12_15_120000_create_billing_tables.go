package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStripeCustomerIDToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("stripe_customer_id").Nullable().Unique()
	})
}

// createSubscriptionsTable holds each customer's subscription as Stripe last
// reported it. billing.Sync rewrites the whole row; nothing else writes it.
func createSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("stripe_customer_id").Unique()
		table.String("stripe_subscription_id").Nullable()
		table.String("status").Length(32)
		table.String("price_id").Nullable()
		table.String("interval").Length(16).Nullable()
		table.Timestamp("current_period_end").Nullable()
		table.Boolean("cancel_at_period_end").Default(false)
		table.String("card_brand").Length(32).Nullable()
		table.String("card_last4").Length(4).Nullable()
		table.Timestamps()
	})
}
