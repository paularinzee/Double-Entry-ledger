package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIdempotencyKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "idempotency_keys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users")
		table.Integer("response_code")
		table.Binary("response_body")
		table.Timestamps()
	})
}
