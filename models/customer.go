package models

type Customer struct {
	CustomerNumber string `db:"customer_number"`
	Name           string `db:"name"`
	Age            int    `db:"age"`
	Email          string `db:"email"`
	PhoneNumber    string `db:"phone_number"`
}