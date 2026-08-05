package models

type Account struct {
	AccountNumber  string  `db:"account_number" json:"account_number"`
	CustomerNumber string  `db:"customer_number" json:"customer_number"`
	AccountType    string  `db:"account_type" json:"account_type"`
	Balance        float64 `db:"balance" json:"balance"`
}