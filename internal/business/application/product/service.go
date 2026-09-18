package product

import (
	"context"

	"simora/internal/business/entity"
)

type BusinessService interface {
	GetByTenantID(ctx context.Context, tenantID uint64) (*entity.Business, error)
}

type ProductService interface {
	Create(ctx context.Context, product *entity.Product) error
	GetByID(ctx context.Context, businessID, id uint64) (*entity.Product, error)
	GetByBusinessID(ctx context.Context, businessID uint64) ([]entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, businessID, id uint64) error
}

type CategoryService interface {
	GetByID(ctx context.Context, businessID, id uint64) (*entity.Category, error)
}

type Service struct {
	productService  ProductService
	businessService BusinessService
	categoryService CategoryService
}

func New(productService ProductService, businessService BusinessService, categoryService CategoryService) *Service {
	return &Service{
		productService:  productService,
		businessService: businessService,
		categoryService: categoryService,
	}
}

func (s *Service) businessID(ctx context.Context, tenantID uint64) (uint64, error) {
	business, err := s.businessService.GetByTenantID(ctx, tenantID)
	if err != nil {
		return 0, err
	}
	return business.ID, nil
}
