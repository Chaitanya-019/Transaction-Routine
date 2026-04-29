package model

import "time"

type Account struct {
	AccountID      int    `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

type Transaction struct {
	TransactionID   int       `json:"transaction_id"`
	AccountID       int       `json:"account_id"`
	OperationTypeID int       `json:"operation_type_id"`
	Amount          float64   `json:"amount"`
	Balance         float64   `json:"balance"`
	EventDate       time.Time `json:"event_date"`
}

// OperationTypes is static reference data — these never change at runtime.
var OperationTypes = map[int]string{
	1: "Normal Purchase",
	2: "Purchase with installments",
	3: "Withdrawal",
	4: "Credit Voucher",
}
