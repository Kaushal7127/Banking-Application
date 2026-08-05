package main

import (
	"banking-system/models"
	"banking-system/repository"
	"banking-system/utils"
	"fmt"
	"strconv"
)

func createCustomer() models.Customer {

	var customer models.Customer

	customer.CustomerNumber = utils.GenerateCustomerNumber()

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

func saveCustomer(customer models.Customer) {

	err := repository.SaveCustomer(customer)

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

	customer, err := repository.GetCustomer(customerNumber)

	if err != nil {
		fmt.Println("Customer Not Found")
		return
	}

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