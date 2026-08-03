package main

import (
	"database/sql"
	"fmt"
	"banking-system/models"
	"banking-system/repository"
	
)

func createExistingCustomerAccount() {

	var customerNumber string

	fmt.Print("Enter Customer Number: ")
	fmt.Scanln(&customerNumber)

	customerName, err := repository.GetCustomerName(customerNumber)

	if err == sql.ErrNoRows {
		fmt.Println("Customer Not Found")
		return
	}

	if err != nil {
		fmt.Println("Database Error:", err)
		return
	}

	fmt.Println()
	fmt.Println("Customer Found")
	fmt.Println("Name :", customerName)

	var account models.Account

	account.CustomerNumber = customerNumber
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

	saveAccount(account)

	fmt.Println()
	fmt.Println("Account Created Successfully!")
	fmt.Println("Account Number :", account.AccountNumber)
}