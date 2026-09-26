package product

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) UpdateProduct(ctx context.Context, req UpdateRequest) (*entity.Product, error) {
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

	product, err := s.productService.GetByID(ctx, businessID, req.ID)
	if err != nil {
		return nil, err
	}
	product.Name = req.Name
	product.CategoryID = req.CategoryID
	product.Description = req.Description
	product.UnitPrice = req.UnitPrice
	product.UnitCost = req.UnitCost
	product.Status = req.Status

	if err := s.productService.Update(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}
