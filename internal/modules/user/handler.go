package user

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"todo/internal/shared"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var create_user_dto CreateUserDTO

	if err := json.NewDecoder(r.Body).Decode(&create_user_dto); err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	if err := create_user_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	user := &User{
		Name:      create_user_dto.Name,
		Email:     create_user_dto.Email,
		Password:  create_user_dto.Password,
		Status:    UserStatusPending,
		Type:      UserTypeRegular,
		CreatedBy: 0,
		UpdatedBy: 0,
	}

	new_user, err := h.svc.CreateUser(ctx, user)
	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserAlreadyExists):
			status = http.StatusConflict
			code = "user_already_exists"
		case errors.Is(err, ErrInvalidUser):
			status = http.StatusBadRequest
			code = "invalid_user"
		}

		log.Printf("CreateUserHandler: error creating user: %v", err)
		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	create_user_response_dto := &UserResponseDTO{
		ID:        new_user.Id,
		Name:      new_user.Name,
		Email:     new_user.Email,
		Status:    string(new_user.Status),
		Type:      string(new_user.Type),
		CreatedBy: new_user.CreatedBy,
		UpdatedBy: new_user.UpdatedBy,
	}

	response := shared.NewAPIResponse("User created successfully", create_user_response_dto)
	shared.WriteJSON(w, http.StatusCreated, response)
}

func (h *UserHandler) GetUserByIDHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id := mux.Vars(r)["user_id"]

	int_user_id, err := strconv.Atoi(user_id)
	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	user, err := h.svc.GetUserByID(ctx, int_user_id)

	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserNotFound):
			status = http.StatusNotFound
			code = "user_not_found"
		}

		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	get_user_response_dto := &UserResponseDTO{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Status:    string(user.Status),
		Type:      string(user.Type),
		CreatedBy: user.CreatedBy,
		UpdatedBy: user.UpdatedBy,
	}

	response_dto := shared.NewAPIResponse("User retrieved successfully", get_user_response_dto)

	shared.WriteJSON(w, http.StatusOK, response_dto)
}

func (h *UserHandler) GetUserByEmailHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	email := mux.Vars(r)["email"]

	user, err := h.svc.GetUserByEmail(ctx, email)
	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserNotFound):
			status = http.StatusNotFound
			code = "user_not_found"
		}

		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	get_user_response_dto := &UserResponseDTO{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Status:    string(user.Status),
		Type:      string(user.Type),
		CreatedBy: user.CreatedBy,
		UpdatedBy: user.UpdatedBy,
	}

	response_dto := shared.NewAPIResponse("User retrieved successfully", get_user_response_dto)
	shared.WriteJSON(w, http.StatusOK, response_dto)
}

func (h *UserHandler) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id := mux.Vars(r)["user_id"]

	int_user_id, err := strconv.Atoi(user_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	var patch_user_dto PatchUserDTO

	err = json.NewDecoder(r.Body).Decode(&patch_user_dto)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	if err := patch_user_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)

		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	user, err := h.svc.UpdateUser(ctx, int_user_id, &patch_user_dto)

	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserNotFound):
			status = http.StatusNotFound
			code = "user_not_found"
		}

		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	update_user_response_dto := &UserResponseDTO{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Status:    string(user.Status),
		Type:      string(user.Type),
		CreatedBy: user.CreatedBy,
		UpdatedBy: user.UpdatedBy,
	}

	response_dto := shared.NewAPIResponse("User updated successfully", update_user_response_dto)
	shared.WriteJSON(w, http.StatusOK, response_dto)
}

func (h *UserHandler) UpdateUserStatusHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id := mux.Vars(r)["user_id"]

	int_user_id, err := strconv.Atoi(user_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	var patch_user_status_dto PatchUserStatusDTO

	err = json.NewDecoder(r.Body).Decode(&patch_user_status_dto)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)

		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	user, err := h.svc.UpdateUserStatus(ctx, int_user_id, &patch_user_status_dto)

	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserNotFound):
			status = http.StatusNotFound
			code = "user_not_found"
		}

		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	user_response_dto := &UserResponseDTO{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Status:    string(user.Status),
		Type:      string(user.Type),
		CreatedBy: user.CreatedBy,
		UpdatedBy: user.UpdatedBy,
	}

	response := shared.NewAPIResponse("user status updated successfully", user_response_dto)
	shared.WriteJSON(w, http.StatusOK, response)
}

func (h *UserHandler) UpdateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id := mux.Vars(r)["user_id"]

	int_user_id, err := strconv.Atoi(user_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	var patch_user_password_dto PatchUserPasswordDTO
	err = json.NewDecoder(r.Body).Decode(&patch_user_password_dto)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	if err := patch_user_password_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)

		return
	}

	user, err := h.svc.UpdateUserPassword(ctx, int_user_id, &patch_user_password_dto)

	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserNotFound):
			status = http.StatusNotFound
			code = "user_not_found"
		}

		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	user_response_dto := &UserResponseDTO{
		ID:        user.Id,
		Name:      user.Name,
		Email:     user.Email,
		Status:    string(user.Status),
		Type:      string(user.Type),
		CreatedBy: user.CreatedBy,
		UpdatedBy: user.UpdatedBy,
	}

	response_dto := shared.NewAPIResponse("user password updated successfully", user_response_dto)
	shared.WriteJSON(w, http.StatusOK, response_dto)
}

func (h *UserHandler) DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user_id := mux.Vars(r)["user_id"]

	int_user_id, err := strconv.Atoi(user_id)

	if err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	err = h.svc.DeleteUser(ctx, int_user_id)

	if err != nil {
		status := http.StatusInternalServerError
		code := "internal_error"

		switch {
		case errors.Is(err, ErrUserNotFound):
			status = http.StatusNotFound
			code = "user_not_found"
		}

		api_error := shared.NewAPIError(code, err.Error(), nil)
		shared.WriteJSON(w, status, api_error)

		return
	}

	response_dto := shared.NewAPIResponse("user deleted successfully", nil)
	shared.WriteJSON(w, http.StatusOK, response_dto)
}
