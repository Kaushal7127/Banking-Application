package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"net/http"
	"banking-system/database"
	"banking-system/handlers"
)

func main() {

	if err := database.ConnectDatabase(); err != nil {
		fmt.Println("Error:", err)
		return
	}

	/*if err := database.CreateTables(); err != nil {
		fmt.Println("Error:", err)
		return
	}*/

	signalChannel := make(chan os.Signal, 1)

	signal.Notify(
		signalChannel,
		os.Interrupt,
		syscall.SIGTERM,
	)

	go func() {

		<-signalChannel

		fmt.Println()
		fmt.Println("Shutdown Signal Received")

		if err := database.CloseDatabase(); err != nil {
			fmt.Println("Error:", err)
		}

		fmt.Println("Application Stopped")

		os.Exit(0)

	}()

	/*var choice int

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

			if err := database.CloseDatabase(); err != nil {
				fmt.Println("Error:", err)
			}

			fmt.Println("\nThank You!")
			return

		default:

			fmt.Println("Invalid Choice")

		}
	}*/
	mux := http.NewServeMux()

	mux.HandleFunc(
    	"POST /customers",
    	handlers.CreateCustomerHandler,
	)

	mux.HandleFunc(
		"GET /customers/{customerNumber}",
		handlers.GetCustomerHandler,
	)

	mux.HandleFunc(
		"POST /accounts",
		handlers.CreateAccountHandler,
	)

	mux.HandleFunc(
		"GET /accounts/{accountNumber}",
		handlers.GetAccountHandler,
	)

	mux.HandleFunc(
		"POST /accounts/deposit",
		handlers.DepositHandler,
	)

	mux.HandleFunc(
		"POST /accounts/withdraw",
		handlers.WithdrawHandler,
)

	fmt.Println("Server Running On :8081")

	err := http.ListenAndServe(
	    ":8081",
	    mux,
	)

	if err != nil {
	    fmt.Println("Error:", err)
	}
}