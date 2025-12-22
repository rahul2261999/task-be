package authentication

import (
	"context"
	"time"
	"todo/internal/modules/user"

	"github.com/golang-jwt/jwt/v5"
)

type AuthenticationService interface {
	Signup(ctx context.Context, req *SignupRequestDto) (*SignupResponseDto, error)
	Signin(ctx context.Context, req *SigninRequestDto) (*SignupResponseDto, error)
}

type authenticationService struct {
	userService user.UserService
}

func NewAuthenticationService(userService user.UserService) AuthenticationService {
	return &authenticationService{userService: userService}
}

func (s *authenticationService) Signup(ctx context.Context, body *SignupRequestDto) (*SignupResponseDto, error) {

	if err := body.Validate(); err != nil {
		return nil, err
	}

	new_user := &user.User{
		Name:     body.Name,
		Email:    body.Email,
		Password: body.Password,
		Type:     user.UserTypeRegular,
		Status:   user.UserStatusPending,
	}

	new_user, err := s.userService.CreateUser(ctx, new_user)

	if err != nil {
		return nil, err
	}

	user_response_dto := &user.UserResponseDTO{
		ID:     new_user.Id,
		Name:   new_user.Name,
		Email:  new_user.Email,
		Status: string(new_user.Status),
		Type:   string(new_user.Type),
	}

	claim := AuthenticationClaim{
		UserId: new_user.Id,
		Email:  new_user.Email,
		Type:   string(new_user.Type),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "todo",
		},
	}

	token, err := GenerateToken(&claim)

	if err != nil {
		return nil, err
	}

	return &SignupResponseDto{
		User:  *user_response_dto,
		Token: *token,
	}, nil
}

func (s *authenticationService) Signin(ctx context.Context, body *SigninRequestDto) (*SignupResponseDto, error) {

	get_user, err := s.userService.GetUserByEmail(ctx, body.Email)

	if err != nil {
		return nil, err
	}

	check_password := user.CompareHashedPassword(get_user.Password, body.Password)

	if !check_password {
		return nil, user.ErrUserInvalidPassword
	}

	claim := AuthenticationClaim{
		UserId: get_user.Id,
		Email:  get_user.Email,
		Type:   string(get_user.Type),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "todo",
		},
	}

	token, err := GenerateToken(&claim)

	if err != nil {
		return nil, err
	}

	user_response_dto := user.UserResponseDTO{
		ID:     get_user.Id,
		Name:   get_user.Name,
		Email:  get_user.Email,
		Status: string(get_user.Status),
		Type:   string(get_user.Type),
	}

	return &SignupResponseDto{
		User:  user_response_dto,
		Token: *token,
	}, nil
}
