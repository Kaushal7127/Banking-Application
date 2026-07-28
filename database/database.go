package database

import (
    "database/sql"
    "fmt"

    _ "modernc.org/sqlite"
)

var DB *sql.DB

func ConnectDatabase() {

	var err error

	DB, err = sql.Open("sqlite", "bank.db")
	if err != nil {
		panic(err)
	}

	err = DB.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Database Connected Successfully")
}