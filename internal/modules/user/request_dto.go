package user

import (
	"errors"
	"strings"
)

type CreateUserDTO struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *CreateUserDTO) Validate() error {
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

type PatchUserDTO struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}

func (r *PatchUserDTO) Validate() error {
	switch {
	case r.Name != nil && len(*r.Name) < 3:
		return errors.New("name must be at least 3 characters long")
	case r.Email != nil && !strings.ContainsRune(*r.Email, '@'):
		return errors.New("email must contain @")
	default:
		return nil
	}
}

type PatchUserStatusDTO struct {
	Status UserStatus `json:"status"`
}

func (r *PatchUserStatusDTO) Validate() error {
	switch {
	case r.Status == "":
		return errors.New("status is required")
	case r.Status != UserStatusPending && r.Status != UserStatusActive && r.Status != UserStatusInactive && r.Status != UserStatusSuspended && r.Status != UserStatusDeleted:
		return errors.New("status is invalid")
	default:
		return nil
	}
}

type PatchUserPasswordDTO struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (r *PatchUserPasswordDTO) Validate() error {
	switch {
	case r.CurrentPassword == "":
		return errors.New("current password is required")
	case r.NewPassword == "":
		return errors.New("new password is required")
	case len(r.NewPassword) < 8:
		return errors.New("new password must be at least 8 characters long")
	case r.CurrentPassword == r.NewPassword:
		return errors.New("new password must be different from current password")
	default:
		return nil
	}
}

type DeleteUserDTO struct {
	ID int `json:"id"`
}

func (r *DeleteUserDTO) Validate() error {
	switch {
	case r.ID <= 0:
		return errors.New("id is required")
	default:
		return nil
	}
}

type GetUserByIDDTO struct {
	ID int `json:"id"`
}

func (r *GetUserByIDDTO) Validate() error {
	switch {
	case r.ID <= 0:
		return errors.New("id is required")
	default:
		return nil
	}
}

type GetUserByEmailDTO struct {
	Email string `json:"email"`
}

func (r *GetUserByEmailDTO) Validate() error {
	switch {
	case r.Email == "":
		return errors.New("email is required")
	case !strings.ContainsRune(r.Email, '@'):
		return errors.New("email must contain @")
	default:
		return nil
	}
}
