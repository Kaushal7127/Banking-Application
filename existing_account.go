package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func createExistingCustomerAccount() {

	var customerNumber string

	fmt.Print("Enter Customer Number: ")
	fmt.Scanln(&customerNumber)

	file, _ := os.Open("data/customers.csv")
	defer file.Close()

	reader := csv.NewReader(file)

	records, _ := reader.ReadAll()

	customerFound := false

	for _, record := range records {

		if record[0] == customerNumber {

			customerFound = true

			fmt.Println()
			fmt.Println("Customer Found")
			fmt.Println("Name :", record[1])

			break
		}
	}

	if !customerFound {

		fmt.Println("Customer Not Found")
		return
	}

	var account Account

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