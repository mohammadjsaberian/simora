package business

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) Update(
	ctx context.Context,
	req UpdateRequest,
) (*entity.Business, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	business, err := s.businessService.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	business.Name = req.Name
	business.BusinessType = req.BusinessType
	business.BusinessSubtype = req.BusinessSubtype
	business.Description = req.Description
	business.Currency = req.Currency
	business.Timezone = req.Timezone

	if err := s.businessService.Update(ctx, business); err != nil {
		return nil, err
	}

	return business, nil
}
