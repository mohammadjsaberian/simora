package login

import (
	"context"

	"simora/internal/user/entity"

	"simora/pkg/auth"
	"simora/pkg/validator"
)

type AuthService interface {
	GeneratePair(
		userID uint64,
		tenantID uint64,
		roleID uint64,
	) (auth.Pair, error)
}

type UserService interface {
	GetByEmail(
		ctx context.Context,
		email string,
	) (entity.User, error)

	ComparePassword(
		user entity.User,
		password string,
	) error
}

type Service struct {
	userService UserService

	authService AuthService

	validator *validator.Validator
}

func New(
	userService UserService,
	authService AuthService,
) *Service {

	return &Service{

		userService: userService,

		authService: authService,

		validator: validator.New(),
	}
}
