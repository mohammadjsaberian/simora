package user

import (
	"context"
	"simora/pkg/richerror/constant"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
)

func (s *Service) Create(
	ctx context.Context,
	user entity.User,
	password string,
) (entity.User, error) {
	const opCreate richerror.Op = "UserService.Create"

	exists, err := s.repo.ExistsByEmail(
		ctx,
		user.Email,
	)
	if err != nil {
		return entity.User{}, err
	}

	if exists {
		return entity.User{}, richerror.New(opCreate).
			WithKind(richerror.KindConflict).
			WithMessage(constant.ErrEmailAlreadyExists)
	}

	passwordHash, err := s.hasher.HashPassword(password)
	if err != nil {
		return entity.User{}, richerror.New(opCreate).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrHashPassword)
	}

	user.PasswordHash = passwordHash

	createdUser, err := s.repo.Create(ctx, user)
	if err != nil {
		return entity.User{}, err
	}

	return createdUser, nil
}
