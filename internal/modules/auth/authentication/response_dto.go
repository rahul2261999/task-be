package authentication

import "todo/internal/modules/user"

type SignupResponseDto struct {
	User  user.UserResponseDTO `json:"user"`
	Token string               `json:"token"`
}
