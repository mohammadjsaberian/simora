package business

import (
	"context"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetByID(
	ctx context.Context,
	id uint64,
) (*entity.Business, error) {
	const op = "application.business.GetByID"

	if id == 0 {
		return nil, richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage("business_id is required")
	}

	return s.businessService.GetByID(ctx, id)
}
