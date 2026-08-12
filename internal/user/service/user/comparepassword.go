package user

import (
	"errors"
	"simora/pkg/richerror/constant"

	"simora/internal/user/entity"
)

var ErrInvalidEmailOrPassword = errors.New(constant.ErrInvalidEmailOrPassword)

func (s *Service) ComparePassword(
	user entity.User,
	password string,
) error {

	if err := s.hasher.ComparePassword(
		user.PasswordHash,
		password,
	); err != nil {
		return ErrInvalidEmailOrPassword
	}

	return nil
}
