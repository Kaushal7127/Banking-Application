/*package database

import "fmt"

func CreateTables() error {

	customerTable := `
	CREATE TABLE IF NOT EXISTS customers (
		customer_number VARCHAR(20) PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		age INTEGER NOT NULL,
		email VARCHAR(100) NOT NULL,
		phone_number VARCHAR(15) NOT NULL
	);`

	accountTable := `
	CREATE TABLE IF NOT EXISTS accounts (
		account_number VARCHAR(20) PRIMARY KEY,
		customer_number VARCHAR(20) NOT NULL,
		account_type VARCHAR(20) NOT NULL,
		balance DECIMAL(15,2) NOT NULL DEFAULT 0,

		CONSTRAINT fk_customer
			FOREIGN KEY(customer_number)
			REFERENCES customers(customer_number)
			ON DELETE CASCADE
	);`

	transactionTable := `
	CREATE TABLE IF NOT EXISTS transactions (
		transaction_id SERIAL PRIMARY KEY,
		account_number VARCHAR(20) NOT NULL,
		transaction_type VARCHAR(20) NOT NULL,
		amount DECIMAL(15,2) NOT NULL,
		balance_after DECIMAL(15,2) NOT NULL,
		transaction_date TIMESTAMP NOT NULL,

		CONSTRAINT fk_account
			FOREIGN KEY(account_number)
			REFERENCES accounts(account_number)
			ON DELETE CASCADE
	);`

	_, err := DB.Exec(customerTable)
	if err != nil {
		return fmt.Errorf("failed to create customers table: %w", err)
	}

	_, err = DB.Exec(accountTable)
	if err != nil {
		return fmt.Errorf("failed to create accounts table: %w", err)
	}

	_, err = DB.Exec(transactionTable)
	if err != nil {
		return fmt.Errorf("failed to create transactions table: %w", err)
	}

	fmt.Println("Database Tables Created Successfully")

	return nil
}*/