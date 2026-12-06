package accounts

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type AccountReconciliation struct {
	AccountID     int64           `json:"account_id"`
	StoredBalance numeric.Decimal `json:"stored_balance"`
	LedgerBalance numeric.Decimal `json:"ledger_balance"`
	Difference    numeric.Decimal `json:"difference"`
	Matches       bool            `json:"matches"`
}

// ReconcileAccount compares the stored balance with the account's ledger total (credits minus debits).
func ReconcileAccount(ctx context.Context, accountID int64) (AccountReconciliation, error) {
	var reconciliation AccountReconciliation
	err := ledgerTransaction(ctx, "reconciliation", func(ctx context.Context) error {
		account, err := model.Query[models.Account]().Where("id", "=", accountID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		credits, err := model.Query[models.Entry]().Where("account_id", "=", accountID).Sum[numeric.Decimal](ctx, "credit")
		if err != nil {
			return err
		}
		debits, err := model.Query[models.Entry]().Where("account_id", "=", accountID).Sum[numeric.Decimal](ctx, "debit")
		if err != nil {
			return err
		}

		ledgerBalance := credits.Sub(debits)
		difference := account.Balance.Sub(ledgerBalance)
		reconciliation = AccountReconciliation{
			AccountID:     account.ID,
			StoredBalance: account.Balance,
			LedgerBalance: ledgerBalance,
			Difference:    difference,
			Matches:       difference.Sign() == 0,
		}
		return nil
	})
	if err != nil {
		return AccountReconciliation{}, err
	}
	return reconciliation, nil
}
