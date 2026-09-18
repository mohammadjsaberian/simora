package category

import (
	"context"

	"simora/internal/business/entity"
)

type BusinessService interface {
	GetByTenantID(ctx context.Context, tenantID uint64) (*entity.Business, error)
}

type CategoryService interface {
	Create(ctx context.Context, category *entity.Category) error
	GetByID(ctx context.Context, businessID, id uint64) (*entity.Category, error)
	GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Category, error)
	Update(ctx context.Context, category *entity.Category) error
	Delete(ctx context.Context, businessID, id uint64) error
}

type Service struct {
	categoryService CategoryService
	businessService BusinessService
}

func New(categoryService CategoryService, businessService BusinessService) *Service {
	return &Service{categoryService: categoryService, businessService: businessService}
}

func (s *Service) businessID(ctx context.Context, tenantID uint64) (uint64, error) {
	business, err := s.businessService.GetByTenantID(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	return business.ID, nil
}
