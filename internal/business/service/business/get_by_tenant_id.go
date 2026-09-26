package business

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) GetByTenantID(
	ctx context.Context,
	tenantID uint64,
) (*entity.Business, error) {
	return s.repository.GetByTenantID(ctx, tenantID)
}
