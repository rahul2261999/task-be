package main

import (
	"fmt"
	"net/http"
	"os"

	"todo/core/db"
	"todo/internal/modules/user"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize the database
	err := db.Init()

	if err != nil {
		fmt.Printf("Failed to initialize database: %v", err)
		panic(err)
	}

	router := mux.NewRouter()
	user.RegisterUserRouter(router)

	app_env := os.Getenv("APP_ENV")
	if app_env == "" {
		app_env = "development"
	}

	app_port := os.Getenv("APP_PORT")
	if app_port == "" {
		app_port = "8080"
	}

	addr := ":" + app_port

	fmt.Printf("Server is running in %s mode on port %s\n", app_env, app_port)
	if err := http.ListenAndServe(addr, router); err != nil {
		fmt.Printf("Server stopped with error: %v\n", err)
	}
}
