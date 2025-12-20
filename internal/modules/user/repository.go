package user

import (
	"context"
)

type UserRepository interface {
	// Create persists a new user and returns the created user
	Create(ctx context.Context, user *User) (*User, error)

	// GetByID returns a user by ID or nil if not found
	GetByID(ctx context.Context, id int) (*User, error)

	// GetByEmail returns a user by email or nil if not found
	GetByEmail(ctx context.Context, email string) (*User, error)

	// Update updates mutable fields and returns the updated user
	Update(ctx context.Context, user_id int, user *User) (*User, error)

	// Delete performs a soft delete
	Delete(ctx context.Context, id int) error
}
