package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransfersTable(ctx context.Context) error {
	return schema.Create(ctx, "transfers", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("user_id")
		table.Text("idempotency_key")
		table.UUID("from_wallet_id")
		table.UUID("to_wallet_id")
		table.BigInteger("amount")
		table.Text("currency")
		table.Text("state").Default("pending")
		table.JSONB("trace_context").Default("{}")
		table.Text("failure_reason").Default("")
		table.Integer("attempts").Default(0)
		table.Timestamp("next_attempt_at").Default("now()")
		table.Integer("version").Default(1)
		table.Timestamps()
	})
}
