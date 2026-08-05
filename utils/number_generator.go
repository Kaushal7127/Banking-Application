package utils

import (
	"database/sql"
	"fmt"
	"strconv"

	"banking-system/database"
)

func GenerateCustomerNumber() string {

	var lastCustomerNumber string

	err := database.DB.QueryRow(
		`SELECT customer_number
		 FROM customers
		 ORDER BY customer_number DESC
		 LIMIT 1`,
	).Scan(&lastCustomerNumber)

	if err == sql.ErrNoRows {
		return "890001"
	}

	if err != nil {
		fmt.Println("Error:", err)
		return "890001"
	}

	number, _ := strconv.Atoi(lastCustomerNumber)
	number++

	return fmt.Sprintf("%06d", number)
}

func GenerateAccountNumber() string {

	var lastAccountNumber string

	err := database.DB.QueryRow(
		`SELECT account_number
		 FROM accounts
		 ORDER BY account_number DESC
		 LIMIT 1`,
	).Scan(&lastAccountNumber)

	if err == sql.ErrNoRows {
		return "23000000001"
	}

	if err != nil {
		fmt.Println("Error:", err)
		return "23000000001"
	}

	number, _ := strconv.Atoi(lastAccountNumber)
	number++

	return strconv.Itoa(number)
}