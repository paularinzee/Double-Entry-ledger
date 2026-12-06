package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").Nullable().References("users").CascadeOnDelete()
		table.Text("name")
		table.Decimal("balance", 19, 4).Default(0.0000)
		table.Text("currency").Default("USD")
		table.Boolean("is_system").Default(false)
		table.Timestamps()
	})
}
