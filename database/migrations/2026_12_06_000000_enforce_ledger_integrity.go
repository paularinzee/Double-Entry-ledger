package migrations

import (
	"context"

	"go.laravel.com/db"
)

func enforceLedgerIntegrity(ctx context.Context) error {
	statements := []string{
		`DO $$
		BEGIN
			IF EXISTS (
				SELECT 1
				FROM accounts a
				LEFT JOIN entries e ON e.account_id = a.id
				GROUP BY a.id, a.balance
				HAVING a.balance <> COALESCE(SUM(e.credit - e.debit), 0)
			) THEN
				RAISE EXCEPTION 'ledger integrity migration blocked: account balances do not match entries'
					USING ERRCODE = '23514';
			END IF;
			IF EXISTS (
				SELECT 1
				FROM entries e
				JOIN accounts a ON a.id = e.account_id
				GROUP BY e.transaction_id
				HAVING SUM(e.debit) <> SUM(e.credit)
					OR COUNT(*) < 2
					OR COUNT(DISTINCT a.currency) <> 1
					OR COUNT(DISTINCT e.operation_type) <> 1
			) THEN
				RAISE EXCEPTION 'ledger integrity migration blocked: transactions are not balanced'
					USING ERRCODE = '23514';
			END IF;
		END $$`,
		`CREATE OR REPLACE FUNCTION enforce_balanced_ledger_transaction() RETURNS trigger
		LANGUAGE plpgsql AS $$
		DECLARE
			debit_total NUMERIC;
			credit_total NUMERIC;
			entry_count BIGINT;
			currency_count BIGINT;
			operation_count BIGINT;
		BEGIN
			SELECT COALESCE(SUM(debit), 0), COALESCE(SUM(credit), 0)
			INTO debit_total, credit_total
			FROM entries
			WHERE transaction_id = NEW.transaction_id;
			SELECT COUNT(*), COUNT(DISTINCT a.currency), COUNT(DISTINCT e.operation_type)
			INTO entry_count, currency_count, operation_count
			FROM entries e
			JOIN accounts a ON a.id = e.account_id
			WHERE e.transaction_id = NEW.transaction_id;
			IF debit_total <> credit_total OR entry_count < 2 OR currency_count <> 1 OR operation_count <> 1 THEN
				RAISE EXCEPTION 'ledger transaction % is not balanced', NEW.transaction_id
					USING ERRCODE = '23514';
			END IF;
			RETURN NULL;
		END $$`,
		`CREATE CONSTRAINT TRIGGER entries_transaction_balanced
		AFTER INSERT ON entries DEFERRABLE INITIALLY DEFERRED
		FOR EACH ROW EXECUTE FUNCTION enforce_balanced_ledger_transaction()`,
		`CREATE OR REPLACE FUNCTION enforce_account_balance_matches_ledger() RETURNS trigger
		LANGUAGE plpgsql AS $$
		DECLARE
			account_key BIGINT;
			stored_balance NUMERIC(19,4);
			ledger_balance NUMERIC;
		BEGIN
			IF TG_TABLE_NAME = 'accounts' THEN
				account_key := NEW.id;
			ELSE
				account_key := NEW.account_id;
			END IF;
			SELECT balance INTO stored_balance FROM accounts WHERE id = account_key;
			IF NOT FOUND THEN
				RETURN NULL;
			END IF;
			SELECT COALESCE(SUM(credit - debit), 0) INTO ledger_balance
			FROM entries WHERE account_id = account_key;
			IF stored_balance <> ledger_balance THEN
				RAISE EXCEPTION 'account % balance does not match its ledger', account_key
					USING ERRCODE = '23514';
			END IF;
			RETURN NULL;
		END $$`,
		`CREATE CONSTRAINT TRIGGER accounts_balance_matches_ledger
		AFTER INSERT OR UPDATE ON accounts DEFERRABLE INITIALLY DEFERRED
		FOR EACH ROW EXECUTE FUNCTION enforce_account_balance_matches_ledger()`,
		`CREATE CONSTRAINT TRIGGER entries_balance_matches_account
		AFTER INSERT ON entries DEFERRABLE INITIALLY DEFERRED
		FOR EACH ROW EXECUTE FUNCTION enforce_account_balance_matches_ledger()`,
		`CREATE OR REPLACE FUNCTION reject_ledger_entry_mutation() RETURNS trigger
		LANGUAGE plpgsql AS $$
		BEGIN
			RAISE EXCEPTION 'ledger entries are immutable; post a correcting transaction instead'
				USING ERRCODE = '23514';
		END $$`,
		`CREATE TRIGGER entries_are_immutable
		BEFORE UPDATE OR DELETE ON entries
		FOR EACH ROW EXECUTE FUNCTION reject_ledger_entry_mutation()`,
		`CREATE TRIGGER entries_cannot_be_truncated
		BEFORE TRUNCATE ON entries
		FOR EACH STATEMENT EXECUTE FUNCTION reject_ledger_entry_mutation()`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
