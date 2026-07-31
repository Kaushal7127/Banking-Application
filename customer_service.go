package main

import (
	"fmt"
	"strconv"
	

	"banking-system/database"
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

	query := `
	INSERT INTO customers
	(customer_number, name, age, email, phone_number)
	VALUES ($1, $2, $3, $4, $5)`

	_, err := database.DB.Exec(
		query,
		customer.CustomerNumber,
		customer.Name,
		customer.Age,
		customer.Email,
		customer.PhoneNumber,
	)

	if err != nil {
		fmt.Println("Error Saving Customer:", err)
		return
	}

	fmt.Println("Customer Saved Successfully")
}

// For customer sync

func viewCustomer() {

	var customerNumber string

	fmt.Print("Enter Customer Number: ")
	fmt.Scanln(&customerNumber)

	query := `
	SELECT
		customer_number,
		name,
		age,
		email,
		phone_number
	FROM customers
	WHERE customer_number = $1`

	var customer Customer

	err := database.DB.QueryRow(
		query,
		customerNumber,
	).Scan(
		&customer.CustomerNumber,
		&customer.Name,
		&customer.Age,
		&customer.Email,
		&customer.PhoneNumber,
	)

	if err != nil {
		fmt.Println("Customer Not Found")
		return

	}

	fmt.Println()
	fmt.Println("            CUSTOMER DETAILS             ")
	fmt.Println("Customer Number :", customer.CustomerNumber)
	fmt.Println("Name            :", customer.Name)
	fmt.Println("Age             :", strconv.Itoa(customer.Age))
	fmt.Println("Email           :", customer.Email)
	fmt.Println("Phone Number    :", customer.PhoneNumber)
}