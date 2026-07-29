package main

import (
	"fmt"

	"banking-system/database"
)

func main() {

	database.ConnectDatabase()
	database.CreateTables()

	var choice int

	for {

		
		fmt.Println("==========================")
		fmt.Println("1. New Customer + Account")
		fmt.Println("2. Existing Customer + New Account")
		fmt.Println("3. Deposit Money")
		fmt.Println("4. Withdraw Money")
		fmt.Println("5. Check Balance")
		fmt.Println("6. View Customer")
		fmt.Println("7. View Customer Accounts")
		fmt.Println("8. Exit")

		fmt.Print("\nEnter Your Choice: ")
		fmt.Scanln(&choice)

		switch choice {

		case 1:

			account := createNewCustomerAccount()

			saveAccount(account)

			fmt.Println()
			fmt.Println("Account Created Successfully!")
			fmt.Println("Account Number :", account.AccountNumber)

		case 2:

			createExistingCustomerAccount()

		case 3:

			creditMoney()

		case 4:

			debitMoney()

		case 5:

			checkBalance()

		case 6:

			viewCustomer()

		case 7:

			viewCustomerAccounts()

		case 8:

			fmt.Println("\nThank You!")
			return

		default:

			fmt.Println("Invalid Choice")

		}
	}
}