package product

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) CreateProduct(ctx context.Context, req CreateRequest) (*entity.Product, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	if _, err := s.categoryService.GetByID(ctx, businessID, req.CategoryID); err != nil {
		return nil, err
	}

	product := &entity.Product{
		BusinessID:  businessID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Description: req.Description,
		UnitPrice:   req.UnitPrice,
		UnitCost:    req.UnitCost,
		Status:      req.Status,
	}
	if err := s.productService.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}
