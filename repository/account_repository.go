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

func GetAccount(
	accountNumber string,
) (models.Account, error) {

	query := `
	SELECT
		account_number,
		customer_number,
		account_type,
		balance
	FROM accounts
	WHERE account_number = $1`

	var account models.Account

	err := database.DB.Get(
		&account,
		query,
		accountNumber,
	)

	return account, err
}

func UpdateBalance(
	accountNumber string,
	balance float64,
) error {

	query := `
	UPDATE accounts
	SET balance = $1
	WHERE account_number = $2`

	_, err := database.DB.Exec(
		query,
		balance,
		accountNumber,
	)

	return err
}