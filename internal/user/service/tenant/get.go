package tenant

import (
	"context"
	"simora/internal/user/entity"
)

func (s *Service) GetByID(
	ctx context.Context,
	id uint64,
) (
	entity.Tenant,
	error,
) {

	return s.repo.GetByID(
		ctx,
		id,
	)
}
