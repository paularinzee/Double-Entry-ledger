package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRiskDecisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "risk_decisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignUUID("transfer_id").References("transfers", "id")
		table.Text("decision")
		table.JSON("reasons").Default("[]")
		table.Text("decided_by")
		table.Text("note").Default("")
		table.Timestamps()
		table.Check(
			"risk_decisions_decision_check",
			"decision IN ('allow', 'review', 'deny', 'approve', 'reject')",
		)
		table.Index("transfer_id", "id").Name("risk_decisions_transfer_id_idx")
	})
}
