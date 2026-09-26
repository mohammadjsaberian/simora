package setup

import (
	"context"

	"simora/internal/business/entity"
)

type BusinessService interface {
	Create(ctx context.Context, business *entity.Business) error
	GetByTenantID(ctx context.Context, tenantID uint64) (*entity.Business, error)
	Update(ctx context.Context, business *entity.Business) error
}

type CategoryService interface {
	Create(ctx context.Context, category *entity.Category) error
	GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Category, error)
}

type Service struct {
	businessService BusinessService
	categoryService CategoryService
}

func New(businessService BusinessService, categoryService CategoryService) *Service {
	return &Service{businessService: businessService, categoryService: categoryService}
}
