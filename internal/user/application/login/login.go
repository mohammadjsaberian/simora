package login

import (
	"context"
	"simora/pkg/convertor"
)

func (s *Service) Login(
	ctx context.Context,
	req LoginRequest,
) (LoginResponse, error) {

	if err := req.Validate(); err != nil {
		return LoginResponse{}, err
	}

	user, err := s.userService.GetByEmail(
		ctx,
		req.Email,
	)
	if err != nil {
		return LoginResponse{}, err
	}

	if err := s.userService.ComparePassword(
		user,
		req.Password,
	); err != nil {
		return LoginResponse{}, err
	}

	tokens, err := s.authService.GeneratePair(
		user.ID,
		user.TenantID,
		user.RoleID,
	)
	if err != nil {
		return LoginResponse{}, err
	}

	return LoginResponse{
		Auth: Auth{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		},

		User: User{
			ID:    user.ID,
			Email: convertor.StringValue(user.Email),
		},
	}, nil
}
