package main

import (
	"banking-system/models"
	"banking-system/repository"
	"banking-system/utils"
	"fmt"
)
func createNewCustomerAccount() models.Account {

	// Create Customer
	customer := createCustomer()

	saveCustomer(customer)

	fmt.Println()
	fmt.Println("Customer Created Successfully!")
	fmt.Println("Customer Number :", customer.CustomerNumber)

	// Create Account
	var account models.Account

	account.CustomerNumber = customer.CustomerNumber

	account.AccountNumber = utils.GenerateAccountNumber()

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

func saveAccount(account models.Account) {

	err := repository.SaveAccount(account)

	if err != nil {
		fmt.Println("Error Saving Account:", err)
		return
	}

	fmt.Println("Account Saved Successfully")

}
