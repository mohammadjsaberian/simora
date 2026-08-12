package apikey

import (
	"context"

	"simora/internal/user/entity"
)

func (s *Service) GetByID(
	ctx context.Context,
	id uint64,
	tenantID uint64,
) (entity.APIKey, error) {

	return s.repo.GetByID(
		ctx,
		id,
		tenantID,
	)
}
