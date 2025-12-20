package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	"todo/internal/shared"
)

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()
	var createUserDTO CreateUserDTO

	err := json.NewDecoder(r.Body).Decode(&createUserDTO)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := createUserDTO.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)

		return
	}

	user := &User{
		Name:      createUserDTO.Name,
		Email:     createUserDTO.Email,
		Password:  createUserDTO.Password,
		Status:    UserStatusPending,
		Type:      UserTypeRegular,
		CreatedBy: 0,
		UpdatedBy: 0,
	}

	new_user, err := h.svc.CreateUser(ctx, user)

	if err != nil {
		fmt.Println("Error creating user:", err)

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	createUserResponseDTO := &CreateUserResponseDTO{
		ID:     new_user.Id,
		Name:   new_user.Name,
		Email:  new_user.Email,
		Status: string(new_user.Status),
	}

	response := shared.NewAPIResponse("User created successfully", *createUserResponseDTO)

	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		fmt.Println("Error encoding response:", err)

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
}
