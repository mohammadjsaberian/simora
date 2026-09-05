package business

import (
	"context"

	"simora/internal/business/entity"
)

type Repository interface {
	Create(ctx context.Context, business *entity.Business) error

	GetByID(ctx context.Context, id uint64) (*entity.Business, error)

	GetByTenantID(ctx context.Context, tenantID uint64) (*entity.Business, error)

	Update(ctx context.Context, business *entity.Business) error

	Delete(ctx context.Context, id uint64) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}
