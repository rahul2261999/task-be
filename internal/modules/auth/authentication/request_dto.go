package authentication

import (
	"errors"
	"strings"
)

type SignupRequestDto struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100"`
}

func (r *SignupRequestDto) Validate() error {
	switch {
	case r.Name == "":
		return errors.New("name is required")
	case len(r.Name) < 3:
		return errors.New("name must be at least 3 characters long")
	case r.Email == "":
		return errors.New("email is required")
	case !strings.ContainsRune(r.Email, '@'):
		return errors.New("email must contain @")
	case r.Password == "":
		return errors.New("password is required")
	case len(r.Password) < 8:
		return errors.New("password must be at least 8 characters long")
	default:
		return nil
	}
}

type SigninRequestDto struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100"`
}

func (r *SigninRequestDto) Validate() error {
	switch {
	case r.Email == "":
		return errors.New("email is required")
	case !strings.ContainsRune(r.Email, '@'):
		return errors.New("email must contain @")
	case r.Password == "":
		return errors.New("password is required")
	case len(r.Password) < 8:
		return errors.New("password must be at least 8 characters long")
	default:
		return nil
	}
}
