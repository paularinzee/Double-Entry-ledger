package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransferstepsTable(ctx context.Context) error {
	return schema.Create(ctx, "transfersteps", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("transfer_id")
		table.Text("step")
		table.Text("outcome")
		table.Text("detail").Default("")
		table.Timestamps()
	})
}
