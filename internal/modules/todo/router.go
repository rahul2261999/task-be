package todo

import (
	"net/http"
	"todo/core/db"

	"github.com/gorilla/mux"
)

func RegisterTodoRouter(router *mux.Router) {
	todo_router := router.PathPrefix("/todo").Subrouter()
	todo_repo := NewTodoRepositorySQL(db.DB)
	todo_service := NewTodoService(todo_repo)
	todo_handler := NewTodoHandler(todo_service)

	todo_router.HandleFunc("", todo_handler.CreateTodoHandler).Methods(http.MethodPost)
	todo_router.HandleFunc("/list", todo_handler.GetTodosByUserIDHandler).Methods(http.MethodGet)
	todo_router.HandleFunc("/{todo_id}", todo_handler.GetTodoByIDHandler).Methods(http.MethodGet)
	todo_router.HandleFunc("/{todo_id}", todo_handler.UpdateTodoHandler).Methods(http.MethodPatch)
	todo_router.HandleFunc("/{todo_id}", todo_handler.DeleteTodoHandler).Methods(http.MethodDelete)
}
