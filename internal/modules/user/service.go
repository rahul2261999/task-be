package user

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	CreateUser(ctx context.Context, user *User) (*User, error)
	GetUserByID(ctx context.Context, user_id int) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	UpdateUser(ctx context.Context, user_id int, data *PatchUserDTO) (*User, error)
	UpdateUserStatus(ctx context.Context, user_id int, data *PatchUserStatusDTO) (*User, error)
	UpdateUserPassword(ctx context.Context, user_id int, data *PatchUserPasswordDTO) (*User, error)
	DeleteUser(ctx context.Context, user_id int) error
}

type userService struct {
	userRepo UserRepository
}

func NewUserService(userRepo UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) CreateUser(ctx context.Context, user *User) (*User, error) {

	check_user, err := s.GetUserByEmail(ctx, user.Email)

	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			check_user = nil
		} else {
			return nil, err
		}
	}

	if check_user != nil {
		return nil, ErrUserAlreadyExists
	}

	user.Password, err = hashPassword(user.Password)

	if err != nil {
		return nil, fmt.Errorf("userService: create user: %w",
			errors.Join(ErrUserInternal, err))
	}

	return s.userRepo.Create(ctx, user)
}

func (s *userService) GetUserByID(ctx context.Context, user_id int) (*User, error) {
	return s.userRepo.GetByID(ctx, user_id)
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}

func (s *userService) UpdateUser(ctx context.Context, user_id int, data *PatchUserDTO) (*User, error) {

	user, err := s.GetUserByID(ctx, user_id)

	if err != nil {
		return nil, err
	}

	if data.Name != nil {
		user.Name = *data.Name
	}
	if data.Email != nil {
		user.Email = *data.Email
	}

	return s.userRepo.Update(ctx, user_id, user)
}

func (s *userService) UpdateUserStatus(ctx context.Context, user_id int, data *PatchUserStatusDTO) (*User, error) {
	user, err := s.GetUserByID(ctx, user_id)

	if err != nil {
		return nil, err
	}

	user.Status = data.Status

	return s.userRepo.Update(ctx, user_id, user)
}

func (s *userService) UpdateUserPassword(ctx context.Context, user_id int, data *PatchUserPasswordDTO) (*User, error) {
	user, err := s.GetUserByID(ctx, user_id)

	if err != nil {
		return nil, err
	}

	check_password := compareHashedPassword(user.Password, data.CurrentPassword)

	if !check_password {
		return nil, ErrUserInvalidPassword
	}

	user.Password, err = hashPassword(data.NewPassword)

	if err != nil {
		return nil, fmt.Errorf("userService: update user password: %w",
			errors.Join(ErrUserInternal, err))
	}

	return s.userRepo.Update(ctx, user_id, user)
}

func (s *userService) DeleteUser(ctx context.Context, user_id int) error {
	_, err := s.GetUserByID(ctx, user_id)

	if err != nil {
		return err
	}

	return s.userRepo.Delete(ctx, user_id)
}

func hashPassword(password string) (string, error) {
	hashed_password, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	return string(hashed_password), nil
}

func compareHashedPassword(hashed_password, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed_password), []byte(password))

	if err != nil {
		return false
	}

	return true
}
