package accounts

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreAccount struct {
	Name     string `json:"name"`
	Currency string `json:"currency" transform:"uppercase"`
}

func (f *StoreAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Currency, rule.Required, rule.Size(3)),
	)
}

type AccountCard struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Balance  string `json:"balance"`
	Currency string `json:"currency"`
}

type TransactionRow struct {
	ID          int64  `json:"id"`
	Reference   string `json:"reference"`
	AccountName string `json:"account_name"`
	Currency    string `json:"currency"`
	Operation   string `json:"operation"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	Direction   string `json:"direction"`
	CreatedAt   string `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	accounts, err := model.Query[models.Account]().
		Where("owner_id", "=", user.ID).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	accountIDs := make([]int64, 0, len(accounts))
	accountNames := make(map[int64]string, len(accounts))
	accountCurrencies := make(map[int64]string, len(accounts))
	balances := make(map[string]numeric.Decimal)
	for _, account := range accounts {
		accountIDs = append(accountIDs, account.ID)
		accountNames[account.ID] = account.Name
		accountCurrencies[account.ID] = account.Currency
		balances[account.Currency] = balances[account.Currency].Add(account.Balance)
	}

	transactionCount := 0
	var entries []models.Entry
	if len(accountIDs) > 0 {
		transactionCount, err = model.Query[models.Entry]().
			WhereIn("account_id", accountIDs).
			CountDistinct(r, "transaction_id")
		if err != nil {
			return web.Fail(err)
		}

		entries, err = model.Query[models.Entry]().
			WhereIn("account_id", accountIDs).
			OrderByDesc("created_at").
			OrderByDesc("id").
			Limit(20).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	cards := make([]AccountCard, 0, len(accounts))
	for _, account := range accounts {
		cards = append(cards, AccountCard{
			ID:       account.ID,
			Name:     account.Name,
			Balance:  formatAmount(account.Balance),
			Currency: account.Currency,
		})
	}

	rows := make([]TransactionRow, 0, len(entries))
	for _, entry := range entries {
		amount, direction := entry.Debit, "+"
		if entry.Credit.Sign() > 0 {
			amount, direction = entry.Credit, "−"
		}

		description := ""
		if entry.Description != nil {
			description = *entry.Description
		}

		rows = append(rows, TransactionRow{
			ID:          entry.ID,
			Reference:   shortReference(entry.TransactionID.String()),
			AccountName: accountNames[entry.AccountID],
			Currency:    accountCurrencies[entry.AccountID],
			Operation:   titleOperation(entry.OperationType),
			Description: description,
			Amount:      formatAmount(amount),
			Direction:   direction,
			CreatedAt:   entry.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	totalBalance := "USD 0.00"
	if len(balances) > 0 {
		currencies := make([]string, 0, len(balances))
		for currency := range balances {
			currencies = append(currencies, currency)
		}
		slices.Sort(currencies)
		parts := make([]string, 0, len(currencies))
		for _, currency := range currencies {
			parts = append(parts, currency+" "+formatAmount(balances[currency]))
		}
		totalBalance = strings.Join(parts, " · ")
	}

	return inertia.Render("Accounts/Index", inertia.Props{
		"accounts":          cards,
		"transactions":      rows,
		"totalAccounts":     len(accounts),
		"totalTransactions": transactionCount,
		"totalBalance":      totalBalance,
		"email":             user.Email,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreAccount]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	ownerID := user.ID
	account := models.Account{
		OwnerID:  &ownerID,
		Name:     strings.TrimSpace(form.Name),
		Currency: form.Currency,
	}
	if err := model.Create(r, &account); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func formatAmount(amount numeric.Decimal) string {
	value := amount.String()
	sign := ""
	if strings.HasPrefix(value, "-") {
		sign, value = "-", strings.TrimPrefix(value, "-")
	}

	whole, fraction, hasFraction := strings.Cut(value, ".")
	var grouped strings.Builder
	for index, digit := range whole {
		if index > 0 && (len(whole)-index)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	if !hasFraction {
		fraction = "00"
	} else if len(fraction) == 1 {
		fraction += "0"
	}

	return sign + grouped.String() + "." + fraction
}

func shortReference(reference string) string {
	if len(reference) > 8 {
		return reference[:8]
	}
	return reference
}

func titleOperation(operation string) string {
	if operation == "" {
		return ""
	}
	return strings.ToUpper(operation[:1]) + operation[1:]
}
