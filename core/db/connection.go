package db

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

// DB is the shared database handle for the application.
var DB *sql.DB

// Init opens a MySQL connection and verifies it is reachable.
func Init() error {

	fmt.Println("INFO: starting connection to the db")

	DB, err := sql.Open("mysql", "root@password(127.0.0.1:3306)/todo?parseTime=true")

	if err != nil {
		fmt.Println("Error: something went wrong while connecting to db: {err} ", err)

		return err
	}

	fmt.Println("INFO: connection to the db successful")

	DB.Ping()

	return nil
}
