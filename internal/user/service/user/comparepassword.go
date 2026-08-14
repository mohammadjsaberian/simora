package user

import (
	"simora/pkg/richerror"

	"simora/internal/user/entity"
	"simora/pkg/richerror/constant"
)

func (s *Service) ComparePassword(
	user entity.User,
	password string,
) error {

	const op richerror.Op = "UserService.ComparePassword"

	if user.PasswordHash == nil {
		return richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidEmailOrPassword)
	}

	if err := s.hasher.ComparePassword(
		*user.PasswordHash,
		password,
	); err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindInvalid).
			WithMessage(constant.ErrInvalidEmailOrPassword)
	}

	return nil
}
