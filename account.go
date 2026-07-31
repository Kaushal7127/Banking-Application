package main

import (
	"fmt"
	"banking-system/database"
	
)

type Account struct {
	AccountNumber string
	CustomerNumber string
	AccountType   string
	Balance        float64
}

/*type Account struct {
	AccountNumber int
	Name          string
	Age           int
	Email         string
	PhoneNumber   string
	Balance       float64
}*/

func createNewCustomerAccount() Account {

	// Create Customer
	customer := createCustomer()

	saveCustomer(customer)

	fmt.Println()
	fmt.Println("Customer Created Successfully!")
	fmt.Println("Customer Number :", customer.CustomerNumber)

	// Create Account
	var account Account

	account.CustomerNumber = customer.CustomerNumber

	account.AccountNumber = generateAccountNumber()

	fmt.Println()
	fmt.Println("Select Account Type")
	fmt.Println("1. Savings")
	fmt.Println("2. Current")

	var choice int
	fmt.Print("Enter Choice: ")
	fmt.Scanln(&choice)

	if choice == 1 {
		account.AccountType = "Savings"
	} else {
		account.AccountType = "Current"
	}

	account.Balance = 0

	return account
}

func saveAccount(account Account) {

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

	if err != nil {
		fmt.Println("Error Saving Account:", err)
		return
	}

	fmt.Println("Account Saved Successfully")
}
