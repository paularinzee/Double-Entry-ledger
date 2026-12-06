package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("event_id").Primary()
		table.UUID("user_id")
		table.Text("recipient")
		table.Text("subject")
		table.Timestamp("sent_at").Default("now()")
		table.Timestamps()
	})
}
