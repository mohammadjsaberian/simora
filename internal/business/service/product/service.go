package product

import (
	"context"

	"simora/internal/business/entity"
)

type Repository interface {
	Create(ctx context.Context, product *entity.Product) error
	GetByID(ctx context.Context, businessID, id uint64) (*entity.Product, error)
	GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, businessID, id uint64) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, product *entity.Product) error {
	return s.repository.Create(ctx, product)
}

func (s *Service) GetByID(ctx context.Context, businessID, id uint64) (*entity.Product, error) {
	return s.repository.GetByID(ctx, businessID, id)
}

func (s *Service) GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Product, error) {
	return s.repository.GetByBusinessID(ctx, businessID)
}

func (s *Service) Update(ctx context.Context, product *entity.Product) error {
	return s.repository.Update(ctx, product)
}

func (s *Service) Delete(ctx context.Context, businessID, id uint64) error {
	return s.repository.Delete(ctx, businessID, id)
}
