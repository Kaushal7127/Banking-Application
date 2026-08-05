package handlers

import (
	"encoding/json"
	"net/http"
	"fmt"
	"banking-system/models"
	"banking-system/repository"
	"banking-system/utils"
)

func CreateAccountHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	var account models.Account

	err := json.NewDecoder(r.Body).Decode(&account)
	if err != nil {
		http.Error(
			w,
			"Invalid Request Body",
			http.StatusBadRequest,
		)
		return
	}

	account.AccountNumber = utils.GenerateAccountNumber()

	err = repository.SaveAccount(account)
	if err != nil {

		fmt.Println("SaveAccount Error:", err)

		http.Error(
			w,
			"Failed To Create Account",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(account)
}

func GetAccountHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	accountNumber := r.PathValue(
		"accountNumber",
	)

	account, err := repository.GetAccount(
		accountNumber,
	)

	if err != nil {
		http.Error(
			w,
			"Account Not Found",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		account,
	)
}

func DepositHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	var transaction models.Transaction

	err := json.NewDecoder(
		r.Body,
	).Decode(&transaction)

	if err != nil {
		http.Error(
			w,
			"Invalid Request Body",
			http.StatusBadRequest,
		)
		return
	}

	account, err := repository.GetAccount(
		transaction.AccountNumber,
	)

	if err != nil {
		http.Error(
			w,
			"Account Not Found",
			http.StatusNotFound,
		)
		return
	}

	account.Balance += transaction.Amount

	err = repository.UpdateBalance(
		account.AccountNumber,
		account.Balance,
	)

	if err != nil {
		http.Error(
			w,
			"Failed To Update Balance",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(account)
}

func WithdrawHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	var transaction models.Transaction

	err := json.NewDecoder(
		r.Body,
	).Decode(&transaction)

	if err != nil {
		http.Error(
			w,
			"Invalid Request Body",
			http.StatusBadRequest,
		)
		return
	}

	if transaction.Amount <= 0 {
		http.Error(
			w,
			"Amount Must Be Greater Than Zero",
			http.StatusBadRequest,
		)
		return
	}

	account, err := repository.GetAccount(
		transaction.AccountNumber,
	)

	if err != nil {
		http.Error(
			w,
			"Account Not Found",
			http.StatusNotFound,
		)
		return
	}

	if account.Balance < transaction.Amount {
		http.Error(
			w,
			"Insufficient Balance",
			http.StatusBadRequest,
		)
		return
	}

	account.Balance -= transaction.Amount

	err = repository.UpdateBalance(
		account.AccountNumber,
		account.Balance,
	)

	if err != nil {
		http.Error(
			w,
			"Failed To Update Balance",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(account)
}