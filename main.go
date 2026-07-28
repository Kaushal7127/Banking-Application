package main

import "fmt"

func main() {

	var choice int

	for {

		fmt.Println("")
		fmt.Println("1. Create Account")
		fmt.Println("2. Credit Money")
		fmt.Println("3. Debit Money")
		fmt.Println("4. Check Balance")
		fmt.Println("5. Exit")

		fmt.Print("Enter your choice: ")
		fmt.Scanln(&choice)

		switch choice {

		case 1:
			details := createAccount()
			saveAccount(details)

			fmt.Println("\nAccount Created Successfully!")
			fmt.Println("Account Number:", details.AccountNumber)

		case 2:
			creditMoney()

		case 3:
			debitMoney()

		case 4:
			checkBalance()

		case 5:
			fmt.Println("Thank you")
			return

		default:
			fmt.Println("Invalid Choice")
		}
	}
}
