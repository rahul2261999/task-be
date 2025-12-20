package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

// DB is the shared database handle for the application.
// It is initialized once in Init and reused by repositories.
var DB *sql.DB

// Init opens a MySQL connection and verifies it is reachable.
// The DSN is read from the DB_DSN environment variable.
// Example: DB_DSN="root:password@(127.0.0.1:3306)/todo?parseTime=true".
func Init() error {
	fmt.Println("INFO: starting connection to the db")

	db_dsn := os.Getenv("DB_DSN")
	if db_dsn == "" {
		return fmt.Errorf("db: missing DB_DSN environment variable")
	}

	db, err := sql.Open("mysql", db_dsn)
	if err != nil {
		return fmt.Errorf("db: open connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return fmt.Errorf("db: ping failed: %w", err)
	}

	DB = db
	fmt.Println("INFO: connection to the db successful")

	return nil
}
