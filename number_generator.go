package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

func generateCustomerNumber() string {

	file, err := os.Open("data/customers.csv")

	if err != nil {
		return "890001"
	}

	defer file.Close()

	reader := csv.NewReader(file)

	records, _ := reader.ReadAll()

	if len(records) == 0 {
		return "890001"
	}

	lastCustomer := records[len(records)-1][0]

	number, _ := strconv.Atoi(lastCustomer)

	number++

	return fmt.Sprintf("%06d", number)
}

func generateAccountNumber() string {

	file, err := os.Open("data/accounts.csv")

	if err != nil {
		return "23000000001"
	}

	defer file.Close()

	reader := csv.NewReader(file)

	records, _ := reader.ReadAll()

	if len(records) == 0 {
		return "23000000001"
	}

	lastAccount := records[len(records)-1][0]

	number, _ := strconv.Atoi(lastAccount)

	number++

	return strconv.Itoa(number)
}