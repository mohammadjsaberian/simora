package user

import (
	"context"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (s *Service) Create(
	ctx context.Context,
	user entity.User,
	password string,
) (entity.User, error) {

	const op richerror.Op = "UserService.Create"

	if user.Email != nil {
		exists, err := s.repo.ExistsByEmail(
			ctx,
			*user.Email,
		)
		if err != nil {
			return entity.User{}, err
		}

		if exists {
			return entity.User{}, richerror.New(op).
				WithKind(richerror.KindConflict).
				WithMessage(constant.ErrEmailAlreadyExists)
		}
	}

	passwordHash, err := s.hasher.HashPassword(password)
	if err != nil {
		return entity.User{}, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(constant.ErrHashPassword)
	}

	user.PasswordHash = &passwordHash

	createdUser, err := s.repo.Create(
		ctx,
		user,
	)
	if err != nil {
		return entity.User{}, err
	}

	return createdUser, nil
}
