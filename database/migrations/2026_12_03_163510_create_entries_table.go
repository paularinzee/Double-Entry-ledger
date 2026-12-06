package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("account_id").References("accounts").RestrictOnDelete()
		table.Decimal("debit", 19, 4).Default("0.0000")
		table.Decimal("credit", 19, 4).Default("0.0000")
		table.UUID("transaction_id")
		table.Enum("operation_type", "deposit", "withdrawal", "transfer").Default("deposit")
		table.Text("description").Nullable()
		table.Timestamps()

		table.Check("ledger_entries_debit_check", "debit >= 0")
		table.Check("ledger_entries_credit_check", "credit >= 0")
		table.Check(
			"check_single_side",
			"(debit > 0 AND credit = 0) OR (debit = 0 AND credit > 0)",
		)

	})
}
