package business

import (
	"context"

	"simora/internal/business/entity"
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
		Description:     req.Description,
		Currency:        req.Currency,
		Timezone:        req.Timezone,
	}

	if err := s.businessService.Create(ctx, business); err != nil {
		return nil, err
	}

	return business, nil
}
