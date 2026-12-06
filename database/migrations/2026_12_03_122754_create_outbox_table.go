package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOutboxTable(ctx context.Context) error {
	return schema.Create(ctx, "outbox", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("event_id").Unique()
		table.Text("subject")
		table.JSON("payload")
		table.JSONB("trace_context").Default("{}")
		table.Timestamps()
	})
}
