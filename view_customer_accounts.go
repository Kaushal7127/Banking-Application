package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

func viewCustomerAccounts() {

	var customerNumber string

	fmt.Print("Enter Customer Number: ")
	fmt.Scanln(&customerNumber)

	// -----------------------------
	// Read Customer Details
	// -----------------------------

	customerFile, err := os.Open("data/customers.csv")
	if err != nil {
		fmt.Println("Error opening customers file.")
		return
	}
	defer customerFile.Close()

	customerReader := csv.NewReader(customerFile)
	customers, _ := customerReader.ReadAll()
	fmt.Println("Customers read from CSV:")
	for _, row := range customers {
		fmt.Println(row)
	}

	customerFound := false

	for i := 0; i < len(customers); i++ {

		if customers[i][0] == customerNumber {

			customerFound = true

			fmt.Println("\n==========================")
			fmt.Println("     CUSTOMER DETAILS")
			fmt.Println("==========================")
			fmt.Println("Customer Number :", customers[i][0])
			fmt.Println("Name            :", customers[i][1])
			fmt.Println("Age             :", customers[i][2])
			fmt.Println("Email           :", customers[i][3])
			fmt.Println("Phone Number    :", customers[i][4])

			break
		}
	}

	if !customerFound {
		fmt.Println("Customer not found.")
		return
	}

	// -----------------------------
	// Read Account Details
	// -----------------------------

	accountFile, err := os.Open("data/accounts.csv")
	if err != nil {
		fmt.Println("Error opening accounts file.")
		return
	}
	defer accountFile.Close()

	accountReader := csv.NewReader(accountFile)
	accounts, _ := accountReader.ReadAll()

	accountFound := false
	accountCount := 1

	fmt.Println("\n==========================")
	fmt.Println("      ACCOUNT DETAILS")
	fmt.Println("==========================")

	for i := 0; i < len(accounts); i++ {

		if accounts[i][1] == customerNumber {

			accountFound = true

			balance, _ := strconv.ParseFloat(accounts[i][3], 64)

			fmt.Printf("\nAccount %d\n", accountCount)
			fmt.Println("--------------------------------")
			fmt.Println("Account Number :", accounts[i][0])
			fmt.Println("Account Type   :", accounts[i][2])
			fmt.Printf("Balance        : %.2f\n", balance)

			accountCount++
		}
	}

	if !accountFound {
		fmt.Println("No accounts found for this customer.")
	}
}