package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	accountHandlers "app/handlers/accounts"
	"app/models"
	"app/tests"
)

func TestDepositRequestIsIdempotent(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
	})
	form := url.Values{
		"idempotency_key": {"deposit-once"},
		"account_id":      {strconv.FormatInt(account.ID, 10)},
		"amount":          {"25.5000"},
	}

	client.ActingAs(&user).Post("/deposit", form).AssertRedirect("/")
	client.ActingAs(&user).Post("/deposit", form).AssertRedirect("/")

	updated, err := model.Find[models.Account](client.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Balance.Cmp(numeric.MustParse("25.5000")) != 0 {
		t.Fatalf("expected balance 25.5000, got %s", updated.Balance)
	}
	entries, err := model.Query[models.Entry]().Where("account_id", "=", account.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Debit.Sign() != 0 || entries[0].Credit.Cmp(numeric.MustParse("25.5000")) != 0 {
		t.Fatalf("deposit must credit the user account; entries: %#v", entries)
	}
	pair, err := model.Query[models.Entry]().Where("transaction_id", "=", entries[0].TransactionID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(pair) != 2 {
		t.Fatalf("expected two entries for deposit, got %d", len(pair))
	}
	var settlementEntry *models.Entry
	for i := range pair {
		if pair[i].AccountID != account.ID {
			settlementEntry = &pair[i]
		}
	}
	if settlementEntry == nil || settlementEntry.Debit.Cmp(numeric.MustParse("25.5000")) != 0 || settlementEntry.Credit.Sign() != 0 {
		t.Fatalf("deposit must debit Settlement; got %#v", settlementEntry)
	}
	reconciliation, err := accountHandlers.ReconcileAccount(client.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reconciliation.Matches || reconciliation.LedgerBalance.Cmp(updated.Balance) != 0 {
		t.Fatalf("expected account to reconcile, got %#v", reconciliation)
	}
	client.AssertDatabaseCount("entries", 2)
}

func TestTransferMovesFundsBetweenOwnedAccounts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	from := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
		account.Name = "From"
	})
	to := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
		account.Name = "To"
	})

	client.ActingAs(&user).Post("/deposit", url.Values{
		"idempotency_key": {"fund-transfer-source"},
		"account_id":      {strconv.FormatInt(from.ID, 10)},
		"amount":          {"80.0000"},
	}).AssertRedirect("/")

	client.ActingAs(&user).Post("/transfer", url.Values{
		"idempotency_key": {"transfer-once"},
		"from_account_id": {strconv.FormatInt(from.ID, 10)},
		"to_account_id":   {strconv.FormatInt(to.ID, 10)},
		"amount":          {"12.2500"},
	}).AssertRedirect("/")

	updatedFrom, err := model.Find[models.Account](client.Context(), from.ID)
	if err != nil {
		t.Fatal(err)
	}
	updatedTo, err := model.Find[models.Account](client.Context(), to.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedFrom.Balance.Cmp(numeric.MustParse("67.7500")) != 0 {
		t.Errorf("expected source balance 67.7500, got %s", updatedFrom.Balance)
	}
	if updatedTo.Balance.Cmp(numeric.MustParse("12.2500")) != 0 {
		t.Errorf("expected destination balance 12.2500, got %s", updatedTo.Balance)
	}
	fromEntries, err := model.Query[models.Entry]().Where("account_id", "=", from.ID).Where("operation_type", "=", "transfer").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	toEntries, err := model.Query[models.Entry]().Where("account_id", "=", to.ID).Where("operation_type", "=", "transfer").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(fromEntries) != 1 || fromEntries[0].Debit.Cmp(numeric.MustParse("12.2500")) != 0 || fromEntries[0].Credit.Sign() != 0 {
		t.Fatalf("transfer must debit the source account; got %#v", fromEntries)
	}
	if len(toEntries) != 1 || toEntries[0].Debit.Sign() != 0 || toEntries[0].Credit.Cmp(numeric.MustParse("12.2500")) != 0 {
		t.Fatalf("transfer must credit the destination account; got %#v", toEntries)
	}
	if fromEntries[0].TransactionID != toEntries[0].TransactionID {
		t.Fatal("transfer entries must share one transaction ID")
	}
	for _, accountID := range []int64{from.ID, to.ID} {
		reconciliation, err := accountHandlers.ReconcileAccount(client.Context(), accountID)
		if err != nil {
			t.Fatal(err)
		}
		if !reconciliation.Matches {
			t.Errorf("account %d does not reconcile: %#v", accountID, reconciliation)
		}
	}
	client.AssertDatabaseCount("entries", 4)
}

func TestAccountOperationsDoNotRevealAnotherUsersAccount(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	otherUser := client.Create(factories.User)
	account := client.Create(factories.Account, func(account *models.Account) {
		ownerID := otherUser.ID
		account.OwnerID = &ownerID
	})

	client.ActingAs(&owner).Post("/withdraw", url.Values{
		"idempotency_key": {"foreign-account-attempt"},
		"account_id":      {strconv.FormatInt(account.ID, 10)},
		"amount":          {"1.0000"},
	}).AssertNotFound()
	client.AssertDatabaseCount("entries", 0)
}

func TestWithdrawalRejectsInsufficientFunds(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
	})

	client.ActingAs(&user).From("/").Post("/withdraw", url.Values{
		"idempotency_key": {"withdraw-too-much"},
		"account_id":      {strconv.FormatInt(account.ID, 10)},
		"amount":          {"1.0000"},
	}).AssertRedirectBackWithErrors("amount")

	updated, err := model.Find[models.Account](client.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Balance.Sign() != 0 {
		t.Fatalf("expected balance to stay at zero, got %s", updated.Balance)
	}
	client.AssertDatabaseCount("entries", 0)
}

func TestTransferRejectsDifferentCurrencies(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	from := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
		account.Balance = numeric.MustParse("10.0000")
	})
	to := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
		account.Currency = "EUR"
	})

	client.ActingAs(&user).Post("/transfer", url.Values{
		"idempotency_key": {"transfer-mismatched-currency"},
		"from_account_id": {strconv.FormatInt(from.ID, 10)},
		"to_account_id":   {strconv.FormatInt(to.ID, 10)},
		"amount":          {"1.0000"},
	}).AssertRedirectBackWithErrors("to_account_id")

	client.AssertDatabaseCount("entries", 0)
}

func TestWithdrawalPostsDebitAndReconciles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
	})
	accountID := strconv.FormatInt(account.ID, 10)

	client.ActingAs(&user).Post("/deposit", url.Values{
		"idempotency_key": {"withdrawal-source-funds"},
		"account_id":      {accountID},
		"amount":          {"10.0000"},
	}).AssertRedirect("/")
	client.ActingAs(&user).Post("/withdraw", url.Values{
		"idempotency_key": {"withdrawal-once"},
		"account_id":      {accountID},
		"amount":          {"3.0000"},
	}).AssertRedirect("/")

	entries, err := model.Query[models.Entry]().Where("account_id", "=", account.ID).Where("operation_type", "=", "withdrawal").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Debit.Cmp(numeric.MustParse("3.0000")) != 0 || entries[0].Credit.Sign() != 0 {
		t.Fatalf("withdrawal must debit the user account; got %#v", entries)
	}
	pair, err := model.Query[models.Entry]().Where("transaction_id", "=", entries[0].TransactionID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(pair) != 2 {
		t.Fatalf("expected two entries for withdrawal, got %d", len(pair))
	}
	var settlementEntry *models.Entry
	for i := range pair {
		if pair[i].AccountID != account.ID {
			settlementEntry = &pair[i]
		}
	}
	if settlementEntry == nil || settlementEntry.Debit.Sign() != 0 || settlementEntry.Credit.Cmp(numeric.MustParse("3.0000")) != 0 {
		t.Fatalf("withdrawal must credit Settlement; got %#v", settlementEntry)
	}
	reconciliation, err := accountHandlers.ReconcileAccount(client.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reconciliation.Matches || reconciliation.StoredBalance.Cmp(numeric.MustParse("7.0000")) != 0 {
		t.Fatalf("expected balance 7.0000 to reconcile, got %#v", reconciliation)
	}
}

func TestReconcileAccountReportsBalanceMismatch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := client.Create(factories.Account, func(account *models.Account) {
		ownerID := user.ID
		account.OwnerID = &ownerID
		account.Balance = numeric.MustParse("4.0000")
	})

	reconciliation, err := accountHandlers.ReconcileAccount(client.Context(), account.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reconciliation.Matches || reconciliation.LedgerBalance.Sign() != 0 || reconciliation.Difference.Cmp(numeric.MustParse("4.0000")) != 0 {
		t.Fatalf("expected reconciliation to report a 4.0000 mismatch, got %#v", reconciliation)
	}
}
