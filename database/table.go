package database

import "fmt"

func CreateTables() {

	customerTable := `
	CREATE TABLE IF NOT EXISTS customers (
		customer_number TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		age INTEGER NOT NULL,
		email TEXT NOT NULL,
		phone_number TEXT NOT NULL
	);`

	accountTable := `
	CREATE TABLE IF NOT EXISTS accounts (
		account_number TEXT PRIMARY KEY,
		customer_number TEXT NOT NULL,
		account_type TEXT NOT NULL,
		balance REAL NOT NULL,
		FOREIGN KEY(customer_number)
			REFERENCES customers(customer_number)
	);`

	transactionTable := `
	CREATE TABLE IF NOT EXISTS transactions (
		transaction_id INTEGER PRIMARY KEY AUTOINCREMENT,
		account_number TEXT NOT NULL,
		transaction_type TEXT NOT NULL,
		amount REAL NOT NULL,
		balance_after REAL NOT NULL,
		transaction_date TEXT NOT NULL,
		FOREIGN KEY(account_number)
			REFERENCES accounts(account_number)
	);`

	_, err := DB.Exec(customerTable)
	if err != nil {
		panic(err)
	}

	_, err = DB.Exec(accountTable)
	if err != nil {
		panic(err)
	}

	_, err = DB.Exec(transactionTable)
	if err != nil {
		panic(err)
	}

	fmt.Println("Database Tables Created Successfully")
}