package main

import (
	"database/sql"
	"fmt"

	"banking-system/database"
	"banking-system/models"
)

func viewCustomerAccounts() {

	var customer models.Customer

	fmt.Print("Enter Customer Number: ")
	fmt.Scanln(&customer.CustomerNumber)

	// -----------------------------
	// Get Customer Details
	// -----------------------------

	err := database.DB.QueryRow(
		`SELECT
			customer_number,
			name,
			age,
			email,
			phone_number
		FROM customers
		WHERE customer_number = $1`,
		customer.CustomerNumber,
	).Scan(
		&customer.CustomerNumber,
		&customer.Name,
		&customer.Age,
		&customer.Email,
		&customer.PhoneNumber,
	)

	if err == sql.ErrNoRows {
		fmt.Println("Customer Not Found")
		return
	}

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	fmt.Println()
	fmt.Println("========== CUSTOMER DETAILS ==========")
	fmt.Println("Customer Number :", customer.CustomerNumber)
	fmt.Println("Name            :", customer.Name)
	fmt.Println("Age             :", customer.Age)
	fmt.Println("Email           :", customer.Email)
	fmt.Println("Phone Number    :", customer.PhoneNumber)

	// -----------------------------
	// Get Account Details
	// -----------------------------

	rows, err := database.DB.Query(
		`SELECT
			account_number,
			account_type,
			balance
		FROM accounts
		WHERE customer_number = $1`,
		customer.CustomerNumber,
	)

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	defer rows.Close()

	fmt.Println()
	fmt.Println("========== ACCOUNT DETAILS ==========")

	accountFound := false
	accountCount := 1

	for rows.Next() {

		accountFound = true

		var account models.Account

		err := rows.Scan(
			&account.AccountNumber,
			&account.AccountType,
			&account.Balance,
		)

		if err != nil {
			fmt.Println("Database Error:", err)
			return
		}

		fmt.Printf("\nAccount %d\n", accountCount)
		fmt.Println("------------------------------")
		fmt.Println("Account Number :", account.AccountNumber)
		fmt.Println("Account Type   :", account.AccountType)
		fmt.Printf("Balance        : %.2f\n", account.Balance)

		accountCount++
	}

	if err := rows.Err(); err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	if !accountFound {
		fmt.Println("No accounts found for this customer.")
	}
}
