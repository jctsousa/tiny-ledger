package model

import "time"

type TransactionType string

const (
	Deposit    TransactionType = "deposit"
	Withdrawal TransactionType = "withdrawal"
)

type Transaction struct {
	ID        int             `json:"id"`
	Type      TransactionType `json:"type"`
	Amount    float64         `json:"amount"`
	Timestamp time.Time       `json:"timestamp"`
}

type TransactionRequest struct {
	Type   TransactionType `json:"type"`
	Amount float64         `json:"amount"`
}

func (t TransactionType) IsValid() bool {
	return t == Deposit || t == Withdrawal
}
