package models

import "time"

type IdempotencyKey struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	IdempotencyKey string    `json:"idempotency_key"`
	ResponseCode   int       `json:"response_code"`
	RequestHash    []byte    `json:"request_hash"`
	ResponseBody   []byte    `json:"response_body"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
