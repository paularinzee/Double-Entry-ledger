package accounts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/observability"
)

var (
	errInvalidAmount        = errors.New("amount must be positive and have no more than four decimal places")
	errInsufficientFunds    = errors.New("not enough funds in this account")
	errDifferentCurrencies  = errors.New("accounts must use the same currency")
	errBalanceLimit         = errors.New("account balance exceeds the supported range")
	errIdempotentReplay     = errors.New("idempotent request already processed")
	errIdempotencyKeyReused = errors.New("idempotency key was already used for another request")
)

type AccountOperation struct {
	IdempotencyKey string `json:"idempotency_key"`
	AccountID      int64  `json:"account_id"`
	Amount         string `json:"amount"`
	Description    string `json:"description"`
}

func (f *AccountOperation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(255)),
		rule.Field(&f.AccountID, rule.Required),
		rule.Field(&f.Amount, rule.Required, rule.Max(20)),
		rule.Field(&f.Description, rule.Max(255)),
	)
}

type TransferOperation struct {
	IdempotencyKey string `json:"idempotency_key"`
	FromAccountID  int64  `json:"from_account_id"`
	ToAccountID    int64  `json:"to_account_id"`
	Amount         string `json:"amount"`
	Description    string `json:"description"`
}

func (f *TransferOperation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(255)),
		rule.Field(&f.FromAccountID, rule.Required),
		rule.Field(&f.ToAccountID, rule.Required),
		rule.Field(&f.Amount, rule.Required, rule.Max(20)),
		rule.Field(&f.Description, rule.Max(255)),
	)
}

func Deposit(r *web.Request) *web.Response {
	form, err := r.Validate[AccountOperation]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := parseOperationAmount(form.Amount)
	if err != nil {
		return web.Invalid("amount", "Enter an amount greater than zero with up to four decimal places.")
	}

	user := models.CurrentUser(r)
	transactionID := uuid.New()
	signature := operationSignature("deposit", []int64{form.AccountID}, amount, form.Description)
	err = ledgerTransaction(r, "deposit", func(ctx context.Context) error {
		replayed, err := claimIdempotencyKey(ctx, user.ID, form.IdempotencyKey, signature)
		if err != nil {
			return err
		}
		if replayed {
			return errIdempotentReplay
		}
		account, err := ownedAccount(ctx, user.ID, form.AccountID)
		if err != nil {
			return err
		}
		settlement, err := settlementAccount(ctx, account.Currency)
		if err != nil {
			return err
		}

		newAccountBalance := account.Balance.Add(amount)
		newSettlementBalance := settlement.Balance.Sub(amount)
		if !withinBalanceRange(newAccountBalance) || !withinBalanceRange(newSettlementBalance) {
			return errBalanceLimit
		}
		account.Balance = newAccountBalance
		settlement.Balance = newSettlementBalance
		if err := model.Save(ctx, &account); err != nil {
			return err
		}
		if err := model.Save(ctx, &settlement); err != nil {
			return err
		}

		description := cleanDescription(form.Description)
		if err := createEntry(ctx, account.ID, zeroAmount(), amount, transactionID, "deposit", description); err != nil {
			return err
		}

		return createEntry(
			ctx,
			settlement.ID,
			amount,
			zeroAmount(),
			transactionID,
			"deposit",
			stringPointer("Deposit to "+account.Name),
		)
	})
	return operationResponse(r, err, "Deposit recorded.")
}

func Withdraw(r *web.Request) *web.Response {
	form, err := r.Validate[AccountOperation]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := parseOperationAmount(form.Amount)
	if err != nil {
		return web.Invalid("amount", "Enter an amount greater than zero with up to four decimal places.")
	}

	user := models.CurrentUser(r)
	transactionID := uuid.New()
	signature := operationSignature("withdrawal", []int64{form.AccountID}, amount, form.Description)
	err = ledgerTransaction(r, "withdrawal", func(ctx context.Context) error {
		replayed, err := claimIdempotencyKey(ctx, user.ID, form.IdempotencyKey, signature)
		if err != nil {
			return err
		}
		if replayed {
			return errIdempotentReplay
		}
		account, err := ownedAccount(ctx, user.ID, form.AccountID)
		if err != nil {
			return err
		}
		if account.Balance.Cmp(amount) < 0 {
			return errInsufficientFunds
		}
		settlement, err := settlementAccount(ctx, account.Currency)
		if err != nil {
			return err
		}

		newAccountBalance := account.Balance.Sub(amount)
		newSettlementBalance := settlement.Balance.Add(amount)
		if !withinBalanceRange(newAccountBalance) || !withinBalanceRange(newSettlementBalance) {
			return errBalanceLimit
		}
		account.Balance = newAccountBalance
		settlement.Balance = newSettlementBalance
		if err := model.Save(ctx, &account); err != nil {
			return err
		}
		if err := model.Save(ctx, &settlement); err != nil {
			return err
		}

		description := cleanDescription(form.Description)
		if err := createEntry(
			ctx,
			account.ID,
			amount,
			zeroAmount(),
			transactionID,
			"withdrawal",
			description,
		); err != nil {
			return err
		}

		return createEntry(
			ctx,
			settlement.ID,
			zeroAmount(),
			amount,
			transactionID,
			"withdrawal",
			stringPointer("Withdrawal from "+account.Name),
		)
	})
	return operationResponse(r, err, "Withdrawal recorded.")
}

func Transfer(r *web.Request) *web.Response {
	form, err := r.Validate[TransferOperation]()
	if err != nil {
		return web.Fail(err)
	}
	amount, err := parseOperationAmount(form.Amount)
	if err != nil {
		return web.Invalid("amount", "Enter an amount greater than zero with up to four decimal places.")
	}
	if form.FromAccountID == form.ToAccountID {
		return web.Invalid("to_account_id", "Choose a different receiving account.")
	}

	user := models.CurrentUser(r)
	transactionID := uuid.New()
	signature := operationSignature("transfer", []int64{form.FromAccountID, form.ToAccountID}, amount, form.Description)
	err = ledgerTransaction(r, "transfer", func(ctx context.Context) error {
		replayed, err := claimIdempotencyKey(ctx, user.ID, form.IdempotencyKey, signature)
		if err != nil {
			return err
		}
		if replayed {
			return errIdempotentReplay
		}
		ids := []int64{form.FromAccountID, form.ToAccountID}
		slices.Sort(ids)
		locked := make(map[int64]models.Account, len(ids))
		for _, id := range ids {
			account, err := ownedAccount(ctx, user.ID, id)
			if err != nil {
				return err
			}
			locked[id] = account
		}

		from := locked[form.FromAccountID]
		to := locked[form.ToAccountID]
		if from.Currency != to.Currency {
			return errDifferentCurrencies
		}
		if from.Balance.Cmp(amount) < 0 {
			return errInsufficientFunds
		}

		newFromBalance := from.Balance.Sub(amount)
		newToBalance := to.Balance.Add(amount)
		if !withinBalanceRange(newFromBalance) || !withinBalanceRange(newToBalance) {
			return errBalanceLimit
		}
		from.Balance = newFromBalance
		to.Balance = newToBalance
		if err := model.Save(ctx, &from); err != nil {
			return err
		}
		if err := model.Save(ctx, &to); err != nil {
			return err
		}

		description := cleanDescription(form.Description)
		if err := createEntry(
			ctx,
			from.ID,
			amount,
			zeroAmount(),
			transactionID,
			"transfer",
			descriptionOr(description, "Transfer to "+to.Name),
		); err != nil {
			return err
		}

		return createEntry(
			ctx,
			to.ID,
			zeroAmount(),
			amount,
			transactionID,
			"transfer",
			descriptionOr(description, "Transfer from "+from.Name),
		)
	})
	return operationResponse(r, err, "Transfer recorded.")
}

// ledgerTransaction runs every posting at SERIALIZABLE isolation and retries
// serialization failures and deadlocks up to three times.
func ledgerTransaction(ctx context.Context, operation string, fn func(context.Context) error) error {
	started := time.Now()
	err := db.TransactionWithAttempts(ctx, 3, func(txCtx context.Context) error {
		if _, err := db.Exec(txCtx, "SET TRANSACTION ISOLATION LEVEL SERIALIZABLE"); err != nil {
			return err
		}
		return fn(txCtx)
	})
	observability.RecordLedgerTransaction(operation, time.Since(started), err != nil && !errors.Is(err, errIdempotentReplay))
	return err
}

type operationSignaturePayload struct {
	Operation   string
	AccountIDs  []int64
	Amount      string
	Description string
}

func operationSignature(operation string, accountIDs []int64, amount numeric.Decimal, description string) string {
	payload, _ := json.Marshal(operationSignaturePayload{Operation: operation, AccountIDs: accountIDs, Amount: amount.String(), Description: strings.TrimSpace(description)})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func claimIdempotencyKey(ctx context.Context, userID int64, key, signature string) (bool, error) {
	now := date.Now(ctx).UTC()
	inserted, err := db.Table("idempotency_keys").InsertOrIgnore(ctx, db.Values{
		"user_id":         userID,
		"idempotency_key": key,
		"response_code":   http.StatusSeeOther,
		"request_hash":    []byte(signature),
		"response_body":   []byte("This request was already recorded."),
		"created_at":      now,
		"updated_at":      now,
	})
	if err != nil {
		return false, err
	}
	if inserted > 0 {
		return false, nil
	}

	existing, err := model.Query[models.IdempotencyKey]().Where("user_id", "=", userID).Where("idempotency_key", "=", key).First(ctx)
	if err != nil {
		return false, err
	}
	if string(existing.RequestHash) != signature {
		return false, errIdempotencyKeyReused
	}
	return true, nil
}

func operationResponse(r *web.Request, err error, success string) *web.Response {
	if errors.Is(err, errIdempotentReplay) {
		inertia.Flash(r, "status", "This request was already recorded.")
	} else if err != nil {
		return operationError(err)
	} else {
		inertia.Flash(r, "status", success)
	}
	return web.RedirectRoute("home")
}

var (
	maxAccountBalance = numeric.MustParse("999999999999999.9999")
	minAccountBalance = numeric.MustParse("-999999999999999.9999")
)

func withinBalanceRange(amount numeric.Decimal) bool {
	return amount.Cmp(minAccountBalance) >= 0 && amount.Cmp(maxAccountBalance) <= 0
}

func ownedAccount(ctx context.Context, userID, accountID int64) (models.Account, error) {
	return model.Query[models.Account]().
		Where("owner_id", "=", userID).
		Where("id", "=", accountID).
		LockForUpdate().
		First(ctx)
}

func settlementAccount(ctx context.Context, currency string) (models.Account, error) {
	query := model.Query[models.Account]().
		WhereNull("owner_id").
		Where("is_system", "=", true).
		Where("currency", "=", currency).
		LockForUpdate()

	account, err := query.First(ctx)
	if err == nil {
		return account, nil
	}
	if _, ok := errors.AsType[*db.NotFoundError](err); !ok {
		return models.Account{}, err
	}

	now := date.Now(ctx).UTC()
	if _, err := db.Table("accounts").InsertOrIgnore(ctx, db.Values{
		"name":       "Settlement Account",
		"currency":   currency,
		"is_system":  true,
		"created_at": now,
		"updated_at": now,
	}); err != nil {
		return models.Account{}, err
	}

	return model.Query[models.Account]().
		WhereNull("owner_id").
		Where("is_system", "=", true).
		Where("currency", "=", currency).
		LockForUpdate().
		First(ctx)
}

func createEntry(
	ctx context.Context,
	accountID int64,
	debit, credit numeric.Decimal,
	transactionID uuid.UUID,
	operation string,
	description *string,
) error {
	entry := models.Entry{
		AccountID:     accountID,
		Debit:         debit,
		Credit:        credit,
		TransactionID: transactionID,
		OperationType: operation,
		Description:   description,
	}

	return model.Create(ctx, &entry)
}

func parseOperationAmount(value string) (numeric.Decimal, error) {
	amount, err := numeric.Parse(strings.TrimSpace(value))
	if err != nil || amount.Sign() <= 0 || amount.Scale() > 4 || amount.Cmp(numeric.MustParse("999999999999999.9999")) > 0 {
		return numeric.Decimal{}, errInvalidAmount
	}

	return amount, nil
}

func operationError(err error) *web.Response {
	switch {
	case errors.Is(err, errInsufficientFunds):
		return web.Invalid("amount", "There are not enough funds in the selected account.")
	case errors.Is(err, errDifferentCurrencies):
		return web.Invalid("to_account_id", "Transfers require accounts with the same currency.")
	case errors.Is(err, errBalanceLimit):
		return web.Invalid("amount", "This amount would exceed the supported account balance.")
	case errors.Is(err, errIdempotencyKeyReused):
		return web.Invalid("idempotency_key", "This request key was already used for different details. A fresh key was issued; submit again.")
	default:
		if _, ok := errors.AsType[*db.NotFoundError](err); ok {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
}

func cleanDescription(description string) *string {
	description = strings.TrimSpace(description)
	if description == "" {
		return nil
	}

	return &description
}

func descriptionOr(description *string, fallback string) *string {
	if description != nil {
		return description
	}

	return &fallback
}

func stringPointer(value string) *string {
	return &value
}

func zeroAmount() numeric.Decimal {
	return numeric.MustParse("0.0000")
}
