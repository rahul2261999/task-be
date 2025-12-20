package user

import (
	"net/http"

	"github.com/gorilla/mux"

	"todo/core/db"
)

// RegisterUserRouter wires the HTTP routes for the user module.
// Flow: HTTP request -> handler -> service -> repository -> DB.
func RegisterUserRouter(router *mux.Router) {
	user_router := router.PathPrefix("/user").Subrouter()

	user_repo := NewUserRepositorySQL(db.DB)
	user_service := NewUserService(user_repo)
	user_handler := NewUserHandler(user_service)

	user_router.HandleFunc("/", user_handler.CreateUserHandler).Methods(http.MethodPost)
	user_router.HandleFunc("/{user_id}", user_handler.GetUserByIDHandler).Methods(http.MethodGet)
	user_router.HandleFunc("/{user_id}", user_handler.UpdateUserHandler).Methods(http.MethodPatch)
	user_router.HandleFunc("/update/status/{user_id}", user_handler.UpdateUserStatusHandler).Methods(http.MethodPatch)
	user_router.HandleFunc("/update/password/{user_id}", user_handler.UpdateUserPasswordHandler).Methods(http.MethodPatch)
	user_router.HandleFunc("/{user_id}", user_handler.DeleteUserHandler).Methods(http.MethodDelete)
}
