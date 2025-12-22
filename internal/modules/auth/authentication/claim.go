package authentication

import (
	"github.com/golang-jwt/jwt/v5"
)

type AuthenticationClaim struct {
	UserId int    `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}
