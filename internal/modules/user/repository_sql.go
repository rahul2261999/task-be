package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type userRepositorySQL struct {
	db *sql.DB
}

// NewUserRepositorySQL constructs a UserRepository backed by a SQL database.
func NewUserRepositorySQL(db *sql.DB) UserRepository {
	return &userRepositorySQL{db: db}
}

func (r *userRepositorySQL) Create(ctx context.Context, user *User) (*User, error) {
	createUserQuery := `
	INSERT INTO users (name, email, password, user_type, status)
	VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, createUserQuery, user.Name, user.Email, user.Password, user.Type, user.Status)

	if err != nil {
		return nil, fmt.Errorf("userRepositorySQL: create user: %w",
			errors.Join(ErrUserInternal, err))
	}

	inserted_id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("userRepositorySQL: fetch last insert id: %w",
			errors.Join(ErrUserInternal, err))
	}

	user.Id = int(inserted_id)

	return user, nil
}

func (r *userRepositorySQL) GetByID(ctx context.Context, id int) (*User, error) {
	getUserQuery := `
	SELECT id, name, email, password, user_type, status
	FROM users
	WHERE id = ?
	`

	row := r.db.QueryRowContext(ctx, getUserQuery, id)

	var user User

	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Password, &user.Type, &user.Status)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("userRepositorySQL: get user by id: %w",
				errors.Join(ErrUserNotFound, err))
		}

		return nil, fmt.Errorf("userRepositorySQL: get user by id: %w",
			errors.Join(ErrUserInternal, err))
	}

	return &user, nil
}

func (r *userRepositorySQL) GetByEmail(ctx context.Context, email string) (*User, error) {

	getUserByEmailQuery := `
	SELECT id, name, email, password, user_type, status
	FROM users
	WHERE email = ?
	`

	row := r.db.QueryRowContext(ctx, getUserByEmailQuery, email)

	var user User

	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Password, &user.Type, &user.Status)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("userRepositorySQL: get user by email: %w",
				errors.Join(ErrUserNotFound, err))
		}

		return nil, fmt.Errorf("userRepositorySQL: get user by email: %w",
			errors.Join(ErrUserInternal, err))
	}

	return &user, nil
}

func (r *userRepositorySQL) Update(ctx context.Context, user_id int, user *User) (*User, error) {
	updateUserQuery := `
	UPDATE users
	SET name = ?, email = ?, status = ?
	WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, updateUserQuery, user.Name, user.Email, user.Status, user_id)

	if err != nil {
		return nil, fmt.Errorf("userRepositorySQL: update user: %w",
			errors.Join(ErrUserInternal, err))
	}

	return user, nil
}

func (r *userRepositorySQL) Delete(ctx context.Context, id int) error {
	deleteUserQuery := `
	UPDATE users
	SET status = 'deleted'
	WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, deleteUserQuery, id)

	if err != nil {
		return fmt.Errorf("userRepositorySQL: delete user: %w",
			errors.Join(ErrUserInternal, err))
	}

	return nil
}
