package main

import (
	"database/sql"
	"fmt"
	"banking-system/database"
	"banking-system/models"
)

// Deposit money 

func creditMoney() {

	var accountNumber string
	var amount float64
	var currentBalance float64

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	fmt.Print("Enter Amount: ")
	fmt.Scanln(&amount)

	err := database.DB.QueryRow(
		"SELECT balance FROM accounts WHERE account_number = $1",
		accountNumber,
	).Scan(&currentBalance)

	if err == sql.ErrNoRows {
		fmt.Println("Account Not Found")
		return
	}

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	newBalance := currentBalance + amount

	_, err = database.DB.Exec(
		"UPDATE accounts SET balance = $1 WHERE account_number = $2",
		newBalance,
		accountNumber,
	)

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	fmt.Println()
	fmt.Println("Money Credited Successfully")
	fmt.Printf("New Balance: %.2f\n", newBalance)
}

// Withdraw Money

func debitMoney() {

	var accountNumber string
	var amount float64
	var currentBalance float64

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	fmt.Print("Enter Amount: ")
	fmt.Scanln(&amount)

	err := database.DB.QueryRow(
		"SELECT balance FROM accounts WHERE account_number = $1",
		accountNumber,
	).Scan(&currentBalance)

	if err == sql.ErrNoRows {
		fmt.Println("Account Not Found")
		return
	}

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	if amount > currentBalance {

		fmt.Println("Insufficient Balance")
		return
	}

	newBalance := currentBalance - amount

	_, err = database.DB.Exec(
		"UPDATE accounts SET balance = $1 WHERE account_number = $2",
		newBalance,
		accountNumber,
	)

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	fmt.Println()
	fmt.Println("Money Debited Successfully")
	fmt.Printf("New Balance: %.2f\n", newBalance)
}

// To Check the Balance

func checkBalance() {

	var account models.Account

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&account.AccountNumber)

	err := database.DB.QueryRow(
		`SELECT
			account_number,
			customer_number,
			account_type,
			balance
		FROM accounts
		WHERE account_number = $1`,
		account.AccountNumber,
	).Scan(
		&account.AccountNumber,
		&account.CustomerNumber,
		&account.AccountType,
		&account.Balance,
	)

	if err == sql.ErrNoRows {
		fmt.Println("Account Not Found")
		return
	}

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	fmt.Println()
	fmt.Println("========== ACCOUNT DETAILS ==========")
	fmt.Println("Account Number  :", account.AccountNumber)
	fmt.Println("Customer Number :", account.CustomerNumber)
	fmt.Println("Account Type    :", account.AccountType)
	fmt.Printf("Current Balance : %.2f\n", account.Balance)
}