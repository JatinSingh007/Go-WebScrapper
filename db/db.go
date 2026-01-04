package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDb() string {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		return fmt.Sprintf("Could not connect to the database: %v", err)
	}
	//
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	err = createTables()
	if err != nil {
		return fmt.Sprintf("Could not create the table: %v", err)
	}

	return ""
}

func createTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS data(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		url TEXT NOT NULL,
		product TEXT NOT NULL,
		price TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := DB.Exec(query)
	if err != nil {
		return err
	}

	return nil
}
