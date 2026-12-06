package migrations

import (
	"context"

	"go.laravel.com/db"
)

func fixSystemAccountTimestamps(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		UPDATE accounts
		SET created_at = COALESCE(created_at, CURRENT_TIMESTAMP),
		    updated_at = COALESCE(updated_at, CURRENT_TIMESTAMP)
		WHERE is_system = TRUE
		  AND (created_at IS NULL OR updated_at IS NULL)
	`)

	return err
}
