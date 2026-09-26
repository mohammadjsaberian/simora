package business

import (
	"context"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (s *Service) Create(
	ctx context.Context,
	req CreateRequest,
) (*entity.Business, error) {
	const op = "application.business.Create"

	if err := req.Validate(); err != nil {
		return nil, err
	}

	business := &entity.Business{
		TenantID:        req.TenantID,
		Name:            req.Name,
		BusinessType:    req.BusinessType,
		BusinessSubtype: req.BusinessSubtype,
		Granularity:     entity.OfferingGranularityCategory,
		Description:     req.Description,
		Currency:        req.Currency,
		Timezone:        req.Timezone,
	}

	if err := s.businessService.Create(ctx, business); err != nil {
		return nil, err
	}

	return business, nil
}

func (s *Service) Bootstrap(
	ctx context.Context,
	req CreateRequest,
) (*entity.Business, error) {
	business, err := s.GetByTenantID(ctx, req.TenantID)
	if err == nil {
		return business, nil
	}
	if !richerror.IsNotFound(err) {
		return nil, err
	}

	business, err = s.Create(ctx, req)
	if !richerror.IsAlreadyExists(err) {
		return business, err
	}

	return s.GetByTenantID(ctx, req.TenantID)
}
