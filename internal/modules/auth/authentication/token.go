package authentication

import (
	"errors"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(claim *AuthenticationClaim) (*string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)

	secret_key := os.Getenv("JWT_AUTHENTICATION_SECRET")

	if secret_key == "" {
		return nil, errors.New("JWT_AUTHENTICATION_SECRET is not configured")
	}

	token_string, err := token.SignedString([]byte(secret_key))

	if err != nil {
		return nil, err
	}

	return &token_string, nil
}

func VerifyToken(token_string string) (*AuthenticationClaim, error) {
	secret_key := os.Getenv("JWT_AUTHENTICATION_SECRET")

	if secret_key == "" {
		return nil, errors.New("JWT_AUTHENTICATION_SECRET is not configured")
	}

	trim_token_string := strings.TrimPrefix(token_string, "Bearer ")

	token, err := jwt.ParseWithClaims(trim_token_string, &AuthenticationClaim{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret_key), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("token is invalid")
	}

	claims, ok := token.Claims.(*AuthenticationClaim)

	if !ok {
		return nil, errors.New("token claims are invalid")
	}

	return claims, nil
}
