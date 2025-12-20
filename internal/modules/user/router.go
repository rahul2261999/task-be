package user

import (
	"net/http"

	"github.com/gorilla/mux"

	"todo/core/db"
)

func RegisterUserRouter(router *mux.Router) {
	user_router := router.PathPrefix("/user").Subrouter()

	user_repository := NewuserRepositorySQL(db.DB)
	user_service := NewUserService(user_repository)
	user_handler := NewUserHandler(user_service)

	user_router.HandleFunc("/create", user_handler.CreateUserHandler).Methods(http.MethodPost)
}
