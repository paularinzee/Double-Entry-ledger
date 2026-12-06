package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createSystemSettlementAccounts(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		CREATE UNIQUE INDEX IF NOT EXISTS accounts_system_currency_unique
		ON accounts (currency)
		WHERE is_system = TRUE
	`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		INSERT INTO accounts (name, balance, currency, is_system, created_at, updated_at)
		SELECT 'Settlement Account', 0.0000, 'USD', TRUE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		WHERE NOT EXISTS (
			SELECT 1 FROM accounts WHERE is_system = TRUE AND currency = 'USD'
		)
	`)

	return err
}
