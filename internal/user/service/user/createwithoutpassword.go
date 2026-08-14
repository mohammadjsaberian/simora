package user

import (
	"context"
	"simora/internal/user/entity"
)

func (s *Service) CreateWithoutPassword(
	ctx context.Context,
	user entity.User,
) (entity.User, error) {

	user.PasswordHash = nil

	return s.repo.Create(
		ctx,
		user,
	)
}
