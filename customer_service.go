package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func createCustomer() Customer {

	var customer Customer

	customer.CustomerNumber = generateCustomerNumber()

	fmt.Print("Enter Name: ")
	fmt.Scanln(&customer.Name)

	fmt.Print("Enter Age: ")
	fmt.Scanln(&customer.Age)

	for {

		fmt.Print("Enter Email: ")
		fmt.Scanln(&customer.Email)

		if validEmail(customer.Email) {
			break
		}

		fmt.Println("Invalid Email")
	}

	for {

		fmt.Print("Enter Phone Number: ")
		fmt.Scanln(&customer.PhoneNumber)

		if validPhone(customer.PhoneNumber) {
			break
		}

		fmt.Println("Invalid Phone Number")
	}

	return customer
}

func saveCustomer(customer Customer) {

	file, _ := os.OpenFile(
		"data/customers.csv",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	data := []string{
		customer.CustomerNumber,
		customer.Name,
		fmt.Sprint(customer.Age),
		customer.Email,
		customer.PhoneNumber,
	}

	writer.Write(data)
}

// For customer sync

func viewCustomer() {

	var customerNumber string

	fmt.Print("Enter Customer Number: ")
	fmt.Scanln(&customerNumber)

	file, _ := os.Open("data/customers.csv")
	defer file.Close()

	reader := csv.NewReader(file)

	records, _ := reader.ReadAll()

	for i := 0; i < len(records); i++ {

		if records[i][0] == customerNumber {

			fmt.Println()
			fmt.Println("========== CUSTOMER DETAILS ==========")
			fmt.Println("Customer Number :", records[i][0])
			fmt.Println("Name            :", records[i][1])
			fmt.Println("Age             :", records[i][2])
			fmt.Println("Email           :", records[i][3])
			fmt.Println("Phone Number    :", records[i][4])

			return
		}
	}

	fmt.Println("Customer Not Found")
}