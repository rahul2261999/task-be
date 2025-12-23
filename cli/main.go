package main

import (
	"fmt"
	"net/http"
	"os"

	"todo/core/db"
	"todo/internal/modules/auth/authentication"
	"todo/internal/modules/auth/authorization"
	"todo/internal/modules/todo"
	"todo/internal/modules/user"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Initialize the database
	godotenv.Load()
	err := db.Init()

	if err != nil {
		fmt.Printf("Failed to initialize database: %v", err)
		panic(err)
	}

	router := mux.NewRouter()

	// Protected subrouter with authorization middleware
	protected := router.NewRoute().Subrouter()
	protected.Use(authorization.AuthorizationMiddleware)

	authentication.RegisterAuthenticationRouter(router)
	user.RegisterUserRouter(protected)
	todo.RegisterTodoRouter(protected)

	// CORS configuration for frontend origin
	corsHandler := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
		handlers.AllowCredentials(),
	)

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
	if err := http.ListenAndServe(addr, corsHandler(router)); err != nil {
		fmt.Printf("Server stopped with error: %v\n", err)
	}
}
