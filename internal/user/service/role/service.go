package role

import (
	"context"

	"simora/internal/user/entity"
)

type Repository interface {
	GetByName(
		ctx context.Context,
		name entity.RoleName,
	) (entity.Role, error)
	GetByID(
		ctx context.Context,
		id uint64,
	) (entity.Role, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
