package role

import (
	"context"
	"simora/internal/user/entity"
)

func (s *Service) GetByID(
	ctx context.Context,
	id uint64,
) (
	entity.Role,
	error,
) {

	return s.repo.GetByID(
		ctx,
		id,
	)
}
