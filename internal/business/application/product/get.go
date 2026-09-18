package product

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) GetProduct(ctx context.Context, req GetRequest) (*entity.Product, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	return s.productService.GetByID(ctx, businessID, req.ID)
}

func (s *Service) ListProducts(ctx context.Context, req ListRequest) ([]entity.Product, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	return s.productService.GetByBusinessID(ctx, businessID)
}
