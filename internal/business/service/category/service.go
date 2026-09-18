package category

import (
	"context"

	"simora/internal/business/entity"
)

type Repository interface {
	Create(ctx context.Context, category *entity.Category) error
	GetByID(ctx context.Context, businessID, id uint64) (*entity.Category, error)
	GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Category, error)
	Update(ctx context.Context, category *entity.Category) error
	Delete(ctx context.Context, businessID, id uint64) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Create(ctx context.Context, category *entity.Category) error {
	return s.repository.Create(ctx, category)
}

func (s *Service) GetByID(ctx context.Context, businessID, id uint64) (*entity.Category, error) {
	return s.repository.GetByID(ctx, businessID, id)
}

func (s *Service) GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Category, error) {
	return s.repository.GetByBusinessID(ctx, businessID)
}

func (s *Service) Update(ctx context.Context, category *entity.Category) error {
	return s.repository.Update(ctx, category)
}

func (s *Service) Delete(ctx context.Context, businessID, id uint64) error {
	return s.repository.Delete(ctx, businessID, id)
}
