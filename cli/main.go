package main

import (
	"fmt"
	"net/http"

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

	fmt.Println("Server is running on port 8080")
	http.ListenAndServe(":8080", router)
}
