package models

type Customer struct {
	CustomerNumber string `db:"customer_number" json:"customer_number"`
	Name           string `db:"name" json:"name"`
	Age            int    `db:"age" json:"age"`
	Email          string `db:"email" json:"email"`
	PhoneNumber    string `db:"phone_number" json:"phone_number"`
}