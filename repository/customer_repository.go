package repository

import (
	"banking-system/database"
	"banking-system/models"
)


func SaveCustomer(customer models.Customer) error {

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

	return err
}

func GetCustomer(customerNumber string) (models.Customer, error) {

	query := `
	SELECT
		customer_number,
		name,
		age,
		email,
		phone_number
	FROM customers
	WHERE customer_number = $1`

	var customer models.Customer

	err := database.DB.Get(
		&customer,
		query,
		customerNumber,
	)

	return customer, err
}