package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Account struct {
	ID        int64           `json:"id"`
	OwnerID   *int64          `json:"owner_id"`
	Name      string          `json:"name"`
	Balance   numeric.Decimal `json:"balance" db:",default"`
	Currency  string          `json:"currency"`
	IsSystem  bool            `json:"is_system" db:",default"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
