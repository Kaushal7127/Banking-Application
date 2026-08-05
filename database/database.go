package database

import (
	"fmt"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

var DB *sqlx.DB

func ConnectDatabase() error {

	err := godotenv.Load()
	if err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	sslMode := os.Getenv("DB_SSLMODE")

	connectionString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host,
		port,
		user,
		password,
		dbName,
		sslMode,
	)

	DB, err = sqlx.Open("pgx", connectionString)
	fmt.Println("Host:", host)
	fmt.Println("Port:", port)
	fmt.Println("Database:", dbName)
	fmt.Println("User:", user)
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	for i := 1; i <= 10; i++ {

		err = DB.Ping()
		if err == nil {
			break
		}

		fmt.Printf(
			"Waiting for PostgreSQL... Attempt %d/10\n",
			i,
		)

		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return fmt.Errorf(
			"failed to connect after multiple attempts: %w",
			err,
		)
		}

	fmt.Println("PostgreSQL Connected Successfully")

	return nil
}

func CloseDatabase() error {

	if DB != nil {

		err := DB.Close()
		if err != nil {
			return fmt.Errorf("failed to close database connection: %w", err)
		}

		fmt.Println("Database Connection Closed")
	}

	return nil
}