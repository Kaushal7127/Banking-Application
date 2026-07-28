package main

import (
	"encoding/csv"
	"fmt"
	"os"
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

func saveAccount(details Account) {

	file, _ := os.OpenFile(
		"data/accounts.csv",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	data := []string{
		details.AccountNumber,
		details.CustomerNumber,
		details.AccountType,
		fmt.Sprintf("%.2f", details.Balance),
	}

	writer.Write(data)
}