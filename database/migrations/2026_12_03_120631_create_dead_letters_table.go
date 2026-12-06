package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDeadLettersTable(ctx context.Context) error {
	return schema.Create(ctx, "dead_letters", func(table *schema.Blueprint) {
		table.ID()
		table.Text("stream")
		table.BigInteger("seq")
		table.Text("subject")
		table.Binary("payload")
		table.Text("error")
		table.Integer("deliveries")
		table.Timestamp("failed_at").Default("now()")
		table.Timestamp("replayed_at").Nullable()
		table.Primary("stream", "seq")
		table.Timestamps()
	})
}
