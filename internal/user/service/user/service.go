package user

import (
	"context"

	"simora/internal/user/entity"
)

type Repository interface {
	ExistsByEmail(
		ctx context.Context,
		email string,
	) (bool, error)

	GetByEmail(
		ctx context.Context,
		email string,
	) (entity.User, error)

	Create(
		ctx context.Context,
		user entity.User,
	) (entity.User, error)

	GetByID(
		ctx context.Context,
		id uint64,
	) (entity.User, error)

	GetByTelegramUserID(
		ctx context.Context,
		telegramUserID int64,
	) (entity.User, error)
}

type PasswordHasher interface {
	HashPassword(
		password string,
	) (string, error)

	ComparePassword(
		hashedPassword string,
		password string,
	) error
}

type Service struct {
	repo   Repository
	hasher PasswordHasher
}

func New(
	repo Repository,
	hasher PasswordHasher,
) *Service {

	return &Service{
		repo:   repo,
		hasher: hasher,
	}
}
