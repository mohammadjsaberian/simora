package user

import (
	"context"
	"simora/internal/user/entity"
)

func (s *Service) GetByID(
	ctx context.Context,
	id uint64,
) (
	entity.User,
	error,
) {

	return s.repo.GetByID(
		ctx,
		id,
	)
}
