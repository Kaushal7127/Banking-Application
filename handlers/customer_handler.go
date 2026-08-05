package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"banking-system/utils"
	"banking-system/repository"
	"banking-system/models"
)

func CreateCustomerHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	var customer models.Customer

	err := json.NewDecoder(r.Body).Decode(&customer)
	if err != nil {
		http.Error(
			w,
			"Invalid Request Body",
			http.StatusBadRequest,
		)
		return
	}

	customer.CustomerNumber = utils.GenerateCustomerNumber()

	err = repository.SaveCustomer(customer)
	if err != nil {
		http.Error(
			w,
			"Failed To Save Customer",
			http.StatusInternalServerError,
		)
		return
	}

	fmt.Println("Customer Received:")
	fmt.Println(customer.Name)
	fmt.Println(customer.Age)
	fmt.Println(customer.Email)
	fmt.Println(customer.PhoneNumber)

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(customer)
}

func GetCustomerHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	customerNumber := r.PathValue("customerNumber")

	customer, err := repository.GetCustomer(customerNumber)
	if err != nil {
		http.Error(
			w,
			"Customer Not Found",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(customer)
}