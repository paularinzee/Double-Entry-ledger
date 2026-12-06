package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_162504_create_accounts_table", Run: createAccountsTable},
	{Name: "2026_12_03_163510_create_entries_table", Run: createEntriesTable},
	{Name: "2026_12_03_165245_create_idempotency_keys_table", Run: createIdempotencyKeysTable},
	{Name: "2026_12_03_214700_create_system_settlement_accounts", Run: createSystemSettlementAccounts},
	{Name: "2026_12_04_000000_fix_system_account_timestamps", Run: fixSystemAccountTimestamps},
	{Name: "2026_12_05_000000_harden_ledger_storage", Run: hardenLedgerStorage},
	{Name: "2026_12_06_000000_enforce_ledger_integrity", Run: enforceLedgerIntegrity},
}
