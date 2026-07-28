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

	var accountNumber int
	var amount float64

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	fmt.Print("Enter Amount: ")
	fmt.Scanln(&amount)

	records := readAccounts()

	for i := 0; i < len(records); i++ {

		number, _ := strconv.Atoi(records[i][0])

		if number == accountNumber {

			balance, _ := strconv.ParseFloat(records[i][5], 64)

			balance = balance + amount

			records[i][5] = fmt.Sprint(balance)

			updateAccounts(records)

			fmt.Println("Money Credited Successfully")
			fmt.Println("New Balance:", balance)

			return
		}
	}

	fmt.Println("Account Not Found")
}

// Withdraw Money

func debitMoney() {

	var accountNumber int
	var amount float64

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	fmt.Print("Enter Amount: ")
	fmt.Scanln(&amount)

	records := readAccounts()

	for i := 0; i < len(records); i++ {

		number, _ := strconv.Atoi(records[i][0])

		if number == accountNumber {

			balance, _ := strconv.ParseFloat(records[i][5], 64)

			if amount > balance {
				fmt.Println("Insufficient Balance")
				return
			}

			balance = balance - amount

			records[i][5] = fmt.Sprint(balance)

			updateAccounts(records)

			fmt.Println("Money Debited Successfully")
			fmt.Println("New Balance:", balance)

			return
		}
	}

	fmt.Println("Account Not Found")
}



func checkBalance() {

	var accountNumber int

	fmt.Print("Enter Account Number: ")
	fmt.Scanln(&accountNumber)

	records := readAccounts()

	for i := 0; i < len(records); i++ {

		number, _ := strconv.Atoi(records[i][0])

		if number == accountNumber {

			fmt.Println("\nAccount Holder:", records[i][1])
			fmt.Println("Current Balance:", records[i][5])

			return
		}
	}

	fmt.Println("Account Not Found")
}