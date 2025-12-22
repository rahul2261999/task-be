package todo

import (
	"encoding/json"
	"net/http"
	"strconv"

	"todo/internal/security/identity"
	"todo/internal/shared"

	"github.com/gorilla/mux"
)

type todoHandler struct {
	svc TodoService
}

func NewTodoHandler(svc TodoService) *todoHandler {
	return &todoHandler{svc: svc}
}

func (h *todoHandler) CreateTodoHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	value := ctx.Value(identity.Key)
	authenticated_user, ok := value.(identity.Identity)
	if !ok {
		api_error := shared.NewAPIError("unauthorized", "Missing or invalid identity in context", nil)
		shared.WriteJSON(w, http.StatusUnauthorized, api_error)
		return
	}

	var create_todo_dto CreateTodoDTO

	if err := json.NewDecoder(r.Body).Decode(&create_todo_dto); err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	if err := create_todo_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	new_todo, err := h.svc.CreateTodo(ctx, authenticated_user.UserID, &create_todo_dto)

	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)

		return
	}

	create_todo_response_dto := &TodoResponseDTO{
		ID:          new_todo.Id,
		Title:       new_todo.Title,
		Description: new_todo.Description,
		Status:      new_todo.Status,
		UserId:      new_todo.UserId,
		DueDate:     new_todo.DueDate,
		CreatedAt:   new_todo.CreatedAt,
		UpdatedAt:   new_todo.UpdatedAt,
		CreatedBy:   new_todo.CreatedBy,
		UpdatedBy:   new_todo.UpdatedBy,
	}

	response := shared.NewAPIResponse("Todo created successfully", create_todo_response_dto)
	shared.WriteJSON(w, http.StatusCreated, response)
}

func (h *todoHandler) GetTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	todo_id := mux.Vars(r)["todo_id"]

	int_todo_id, err := strconv.Atoi(todo_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	todo, err := h.svc.GetTodoByID(ctx, int_todo_id)

	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	get_todo_response_dto := &TodoResponseDTO{
		ID:          todo.Id,
		Title:       todo.Title,
		Description: todo.Description,
		Status:      todo.Status,
		UserId:      todo.UserId,
		DueDate:     todo.DueDate,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
		CreatedBy:   todo.CreatedBy,
		UpdatedBy:   todo.UpdatedBy,
	}

	response := shared.NewAPIResponse("Todo retrieved successfully", get_todo_response_dto)
	shared.WriteJSON(w, http.StatusOK, response)
}

func (h *todoHandler) GetTodosByUserIDHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	value := ctx.Value(identity.Key)
	id, ok := value.(identity.Identity)
	if !ok {
		api_error := shared.NewAPIError("unauthorized", "Missing or invalid identity in context", nil)
		shared.WriteJSON(w, http.StatusUnauthorized, api_error)
		return
	}

	todos, err := h.svc.GetTodosByUserID(ctx, id.UserID)

	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	get_todos_response_dto := make([]TodoResponseDTO, len(todos))
	for i, todo := range todos {
		get_todos_response_dto[i] = TodoResponseDTO{
			ID:          todo.Id,
			Title:       todo.Title,
			Description: todo.Description,
			Status:      todo.Status,
			UserId:      todo.UserId,
			DueDate:     todo.DueDate,
			CreatedAt:   todo.CreatedAt,
			UpdatedAt:   todo.UpdatedAt,
			CreatedBy:   todo.CreatedBy,
			UpdatedBy:   todo.UpdatedBy,
		}
	}

	response := shared.NewAPIResponse("Todos retrieved successfully", get_todos_response_dto)
	shared.WriteJSON(w, http.StatusOK, response)
}

func (h *todoHandler) UpdateTodoHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	todo_id := mux.Vars(r)["todo_id"]

	int_todo_id, err := strconv.Atoi(todo_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	value := ctx.Value(identity.Key)
	id, ok := value.(identity.Identity)

	if !ok {
		api_error := shared.NewAPIError("unauthorized", "Missing or invalid identity in context", nil)
		shared.WriteJSON(w, http.StatusUnauthorized, api_error)
		return
	}

	var update_todo_dto UpdateTodoDTO

	if err := json.NewDecoder(r.Body).Decode(&update_todo_dto); err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	if err := update_todo_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	// Ensure the authenticated user owns this todo before allowing updates.
	existing_todo, err := h.svc.GetTodoByID(ctx, int_todo_id)

	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	if existing_todo.UserId != id.UserID {
		api_error := shared.NewAPIError("forbidden", "You are not allowed to update this todo", nil)
		shared.WriteJSON(w, http.StatusForbidden, api_error)

		return
	}

	updated_todo, err := h.svc.UpdateTodo(ctx, int_todo_id, &update_todo_dto)

	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	update_todo_response_dto := &TodoResponseDTO{
		ID:          updated_todo.Id,
		Title:       updated_todo.Title,
		Description: updated_todo.Description,
		Status:      updated_todo.Status,
		UserId:      updated_todo.UserId,
		DueDate:     updated_todo.DueDate,
		CreatedAt:   updated_todo.CreatedAt,
		UpdatedAt:   updated_todo.UpdatedAt,
		CreatedBy:   updated_todo.CreatedBy,
		UpdatedBy:   updated_todo.UpdatedBy,
	}

	response := shared.NewAPIResponse("Todo updated successfully", update_todo_response_dto)
	shared.WriteJSON(w, http.StatusOK, response)
}

func (h *todoHandler) DeleteTodoHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	todo_id := mux.Vars(r)["todo_id"]

	int_todo_id, err := strconv.Atoi(todo_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	err = h.svc.DeleteTodo(ctx, int_todo_id)
	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	response := shared.NewAPIResponse("Todo deleted successfully", nil)
	shared.WriteJSON(w, http.StatusOK, response)
}
