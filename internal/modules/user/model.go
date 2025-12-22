package user

import (
	"errors"
	"time"
)

type UserType string

const (
	UserTypeRegular UserType = "regular"
	UserTypeAdmin   UserType = "admin"
)

type UserStatus string

const (
	UserStatusPending   UserStatus = "pending"
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusDeleted   UserStatus = "deleted"
)

type User struct {
	Id        int        `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"`
	Type      UserType   `json:"type"`
	Status    UserStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

var (
	ErrUserNotFound = errors.New("user not found")

	// User already exists (unique constraint violations)
	ErrUserAlreadyExists = errors.New("user already exists")

	// Invalid user input (domain validation)
	ErrInvalidUser = errors.New("invalid user")

	// User is not allowed to perform an action
	ErrUserUnauthorized = errors.New("user unauthorized")

	// User is disabled / inactive
	ErrUserInactive = errors.New("user inactive")

	// Generic internal domain failure
	// Used when infra fails but should not leak details
	ErrUserInternal = errors.New("user internal error")

	ErrUserInvalidPassword = errors.New("user invalid password")
)
