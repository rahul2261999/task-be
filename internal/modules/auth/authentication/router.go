package authentication

import (
	"net/http"
	"todo/core/db"
	"todo/internal/modules/user"

	"github.com/gorilla/mux"
)

func RegisterAuthenticationRouter(router *mux.Router) {
	authentication_router := router.PathPrefix("/auth").Subrouter()

	user_repo := user.NewUserRepositorySQL(db.DB)
	user_service := user.NewUserService(user_repo)

	authentication_service := NewAuthenticationService(user_service)
	authentication_handler := NewAuthenticationHandler(authentication_service)

	authentication_router.HandleFunc("/signup", authentication_handler.SignupHandler).Methods(http.MethodPost)
	authentication_router.HandleFunc("/signin", authentication_handler.SigninHandler).Methods(http.MethodPost)
}
