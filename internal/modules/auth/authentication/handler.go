package authentication

import (
	"encoding/json"
	"errors"
	"net/http"
	"todo/internal/modules/user"
	"todo/internal/shared"
)

type AuthenticationHandler struct {
	svc AuthenticationService
}

func NewAuthenticationHandler(svc AuthenticationService) *AuthenticationHandler {
	return &AuthenticationHandler{svc: svc}
}

func (h *AuthenticationHandler) SignupHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var signup_request_dto SignupRequestDto

	if err := json.NewDecoder(r.Body).Decode(&signup_request_dto); err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	if err := signup_request_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	signup_response_dto, err := h.svc.Signup(ctx, &signup_request_dto)

	if err != nil {
		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	response := shared.NewAPIResponse("User signed up successfully", signup_response_dto)
	shared.WriteJSON(w, http.StatusCreated, response)
}

func (h *AuthenticationHandler) SigninHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var signin_request_dto SigninRequestDto

	if err := json.NewDecoder(r.Body).Decode(&signin_request_dto); err != nil {
		api_error := shared.NewAPIError("bad_request", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	if err := signin_request_dto.Validate(); err != nil {
		api_error := shared.NewAPIError("validation_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusBadRequest, api_error)
		return
	}

	signin_response_dto, err := h.svc.Signin(ctx, &signin_request_dto)
	if err != nil {
		if errors.Is(err, user.ErrUserInvalidPassword) {
			api_error := shared.NewAPIError("invalid_credentials", "Invalid credentials", nil)
			shared.WriteJSON(w, http.StatusUnauthorized, api_error)
			return
		}

		if errors.Is(err, user.ErrUserNotFound) {
			api_error := shared.NewAPIError("user_not_found", "User not found", nil)
			shared.WriteJSON(w, http.StatusNotFound, api_error)
			return
		}

		api_error := shared.NewAPIError("internal_error", err.Error(), nil)
		shared.WriteJSON(w, http.StatusInternalServerError, api_error)
		return
	}

	response := shared.NewAPIResponse("User logged in successfully", signin_response_dto)
	shared.WriteJSON(w, http.StatusOK, response)
}
