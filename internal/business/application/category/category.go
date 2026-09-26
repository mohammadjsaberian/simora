package category

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) CreateCategory(ctx context.Context, req CreateRequest) (*entity.Category, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	category := &entity.Category{BusinessID: businessID, Name: req.Name}
	if err := s.categoryService.Create(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *Service) GetCategory(ctx context.Context, req IDRequest) (*entity.Category, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	return s.categoryService.GetByID(ctx, businessID, req.ID)
}

func (s *Service) ListCategories(ctx context.Context, req ListRequest) ([]entity.Category, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	return s.categoryService.GetByBusinessID(ctx, businessID)
}

func (s *Service) UpdateCategory(ctx context.Context, req UpdateRequest) (*entity.Category, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}
	category, err := s.categoryService.GetByID(ctx, businessID, req.ID)
	if err != nil {
		return nil, err
	}
	category.Name = req.Name
	if err := s.categoryService.Update(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *Service) DeleteCategory(ctx context.Context, req IDRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	businessID, err := s.businessID(ctx, req.TenantID)
	if err != nil {
		return err
	}
	return s.categoryService.Delete(ctx, businessID, req.ID)
}
