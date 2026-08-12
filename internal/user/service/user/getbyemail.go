package user

import (
	"context"

	"simora/internal/user/entity"
)

func (s *Service) GetByEmail(
	ctx context.Context,
	email string,
) (entity.User, error) {

	return s.repo.GetByEmail(
		ctx,
		email,
	)
}
