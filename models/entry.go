package models

import (
	"time"

	"github.com/google/uuid"
	"go.laravel.com/numeric"
)

type Entry struct {
	ID            int64           `json:"id"`
	AccountID     int64           `json:"account_id"`
	Debit         numeric.Decimal `json:"debit"`
	Credit        numeric.Decimal `json:"credit"`
	TransactionID uuid.UUID       `json:"transaction_id"`
	OperationType string          `json:"operation_type"`
	Description   *string         `json:"description"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}
