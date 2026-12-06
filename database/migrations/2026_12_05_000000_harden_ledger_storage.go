package migrations

import (
	"context"

	"go.laravel.com/db"
)

func hardenLedgerStorage(ctx context.Context) error {
	statements := []string{
		`ALTER TABLE idempotency_keys ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255)`,
		`ALTER TABLE idempotency_keys ADD COLUMN IF NOT EXISTS request_hash BYTEA`,
		`UPDATE idempotency_keys SET idempotency_key = 'legacy-' || id::text WHERE idempotency_key IS NULL`,
		`UPDATE idempotency_keys SET request_hash = convert_to('legacy-request:' || id::text, 'UTF8') WHERE request_hash IS NULL`,
		`UPDATE accounts SET created_at = COALESCE(created_at, CURRENT_TIMESTAMP), updated_at = COALESCE(updated_at, CURRENT_TIMESTAMP)`,
		`UPDATE entries SET created_at = COALESCE(created_at, CURRENT_TIMESTAMP), updated_at = COALESCE(updated_at, CURRENT_TIMESTAMP)`,
		`UPDATE idempotency_keys SET created_at = COALESCE(created_at, CURRENT_TIMESTAMP), updated_at = COALESCE(updated_at, CURRENT_TIMESTAMP)`,
		`ALTER TABLE idempotency_keys ALTER COLUMN idempotency_key SET NOT NULL`,
		`ALTER TABLE idempotency_keys ALTER COLUMN request_hash SET NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idempotency_keys_user_key_unique ON idempotency_keys (user_id, idempotency_key)`,
		`CREATE INDEX IF NOT EXISTS entries_account_created_id_idx ON entries (account_id, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS entries_transaction_id_idx ON entries (transaction_id)`,
		`ALTER TABLE accounts ALTER COLUMN created_at SET DEFAULT CURRENT_TIMESTAMP, ALTER COLUMN created_at SET NOT NULL, ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP, ALTER COLUMN updated_at SET NOT NULL`,
		`ALTER TABLE entries ALTER COLUMN created_at SET DEFAULT CURRENT_TIMESTAMP, ALTER COLUMN created_at SET NOT NULL, ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP, ALTER COLUMN updated_at SET NOT NULL`,
		`ALTER TABLE idempotency_keys ALTER COLUMN created_at SET DEFAULT CURRENT_TIMESTAMP, ALTER COLUMN created_at SET NOT NULL, ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP, ALTER COLUMN updated_at SET NOT NULL`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
