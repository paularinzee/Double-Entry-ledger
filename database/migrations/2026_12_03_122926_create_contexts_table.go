package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContextsTable(ctx context.Context) error {
	return schema.Create(ctx, "contexts", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamps()
	})
}
