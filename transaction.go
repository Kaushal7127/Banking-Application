package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

func readAccounts() [][]string {

	file, _ := os.Open("data/accounts.csv")

	reader := csv.NewReader(file)

	records, _ := reader.ReadAll()

	file.Close()

	return records
}

func updateAccounts(records [][]string) {

	file, _ := os.Create("data/accounts.csv")

	writer := csv.NewWriter(file)

	writer.WriteAll(records)

	writer.Flush()

	file.Close()
}


// Deposit money 

func creditMoney() {

	var accountNumber string
	var amount float64

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	fmt.Print("Enter Amount: ")
	fmt.Scanln(&amount)

	records := readAccounts()

	for i := 0; i < len(records); i++ {

		if records[i][0] == accountNumber {

			balance, _ := strconv.ParseFloat(records[i][3], 64)

			balance += amount

			records[i][3] = fmt.Sprintf("%.2f", balance)

			updateAccounts(records)

			fmt.Println()
			fmt.Println("Money Credited Successfully")
			fmt.Println("New Balance:", balance)

			return
		}
	}

	fmt.Println("Account Not Found")
}

// Withdraw Money

func debitMoney() {

	var accountNumber string
	var amount float64

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	fmt.Print("Enter Amount: ")
	fmt.Scanln(&amount)

	records := readAccounts()

	for i := 0; i < len(records); i++ {

		if records[i][0] == accountNumber {

			balance, _ := strconv.ParseFloat(records[i][3], 64)

			if amount > balance {

				fmt.Println("Insufficient Balance")
				return
			}

			balance -= amount

			records[i][3] = fmt.Sprintf("%.2f", balance)

			updateAccounts(records)

			fmt.Println()
			fmt.Println("Money Debited Successfully")
			fmt.Println("New Balance:", balance)

			return
		}
	}

	fmt.Println("Account Not Found")
}



func checkBalance() {

	var accountNumber string

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	records := readAccounts()

	for i := 0; i < len(records); i++ {

		if records[i][0] == accountNumber {

			fmt.Println()
			fmt.Println("========== ACCOUNT DETAILS ==========")
			fmt.Println("Account Number  :", records[i][0])
			fmt.Println("Customer Number :", records[i][1])
			fmt.Println("Account Type    :", records[i][2])
			fmt.Println("Current Balance :", records[i][3])

			return
		}
	}

	fmt.Println("Account Not Found")
}