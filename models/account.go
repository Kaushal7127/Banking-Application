package models

type Account struct {
	AccountNumber  string  `db:"account_number"`
	CustomerNumber string  `db:"customer_number"`
	AccountType    string  `db:"account_type"`
	Balance        float64 `db:"balance"`
}