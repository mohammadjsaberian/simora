package tenant

import (
	"context"

	"simora/internal/user/entity"
)

type Repository interface {
	ExistsByName(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, tenant entity.Tenant) (entity.Tenant, error)
	GetByID(ctx context.Context, id uint64) (entity.Tenant, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
