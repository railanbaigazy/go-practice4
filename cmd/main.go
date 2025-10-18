package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

const dbURL = "postgres://user:password@localhost:5430/mydatabase?sslmode=disable"

func main() {
	db, err := sqlx.Open("postgres", dbURL)

	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatal("DB not reachable:", err)
	}

	fmt.Println("Connected to DB...")
}

func InsertUser(db *sqlx.DB, user User) error {
	query := `INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`

	_, err := db.NamedExec(query, user)

	return err
}

func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User

	query := `SELECT * FROM users`
	err := db.Select(&users, query)

	return users, err
}

func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var user User

	query := `SELECT * FROM users WHERE id=$1`
	err := db.Get(&user, query, id)

	return user, err
}

func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	var fromBalance float64

	err = tx.Get(&fromBalance, "SELECT balance FROM users WHERE id=$1", fromID)
	if err != nil {
		return err
	}

	if fromBalance < amount {
		return fmt.Errorf("balance is not enough")
	}

	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id = $2", amount, fromID)
	if err != nil {
		return err
	}

	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		return err
	}

	return tx.Commit()
}
