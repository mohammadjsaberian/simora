package business

import (
	"context"

	"simora/internal/business/entity"
)

func (s *Service) GetByID(
	ctx context.Context,
	tenantID uint64,
) (*entity.Business, error) {
	return s.repository.GetByID(ctx, tenantID)
}
