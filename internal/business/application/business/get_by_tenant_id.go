package business

import (
	"context"
	"simora/internal/business/constant"

	"simora/internal/business/entity"
	"simora/pkg/richerror"
)

func (s *Service) GetByTenantID(
	ctx context.Context,
	tenantID uint64,
) (*entity.Business, error) {
	const op = "application.business.GetByTenantID"

	if tenantID == 0 {
		return nil, richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrTenantIDRequired)
	}

	return s.businessService.GetByTenantID(ctx, tenantID)
}
