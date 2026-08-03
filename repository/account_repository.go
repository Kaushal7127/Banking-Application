package repository

import (
	"banking-system/database"
	"banking-system/models"
)
func SaveAccount(account models.Account) error {

	query := `
	INSERT INTO accounts
	(account_number, customer_number, account_type, balance)
	VALUES ($1, $2, $3, $4)`

	_, err := database.DB.Exec(
		query,
		account.AccountNumber,
		account.CustomerNumber,
		account.AccountType,
		account.Balance,
	)

	return err
}


func GetCustomerName(customerNumber string) (string, error) {

	query := `
	SELECT name
	FROM customers
	WHERE customer_number = $1`

	var customerName string

	err := database.DB.Get(
		&customerName,
		query,
		customerNumber,
	)

	return customerName, err
}