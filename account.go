package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
)

type Account struct {
	AccountNumber int
	Name          string
	Age           int
	Email         string
	PhoneNumber   string
	Balance       float64
}

func createAccount() Account {

	var details Account

	details.AccountNumber = rand.Intn(900000) + 100000

	fmt.Print("Enter Name: ")
	fmt.Scanln(&details.Name)

	fmt.Print("Enter Age: ")
	fmt.Scanln(&details.Age)

	fmt.Print("Enter Email: ")
	fmt.Scanln(&details.Email)

	fmt.Print("Enter Phone Number: ")
	fmt.Scanln(&details.PhoneNumber)

	details.Balance = 0

	return details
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
		fmt.Sprint(details.AccountNumber),
		details.Name,
		fmt.Sprint(details.Age),
		details.Email,
		details.PhoneNumber,
		fmt.Sprint(details.Balance),
	}

	writer.Write(data)
}