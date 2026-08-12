package server

import (
	"context"
	"simora/internal/user/application/login"

	loginv1 "simora/contract/proto/user/v1/login"
)

func (s *Server) Login(
	ctx context.Context,
	req *loginv1.LoginRequest,
) (
	*loginv1.LoginResponse,
	error,
) {

	result, err := s.loginUC.Login(
		ctx,
		login.LoginRequest{

			Email: req.GetEmail(),

			Password: req.GetPassword(),
		},
	)

	if err != nil {

		return nil, s.grpcError(err)
	}

	return &loginv1.LoginResponse{

		Auth: &loginv1.Auth{

			AccessToken: result.Auth.AccessToken,

			RefreshToken: result.Auth.RefreshToken,
		},

		User: &loginv1.User{

			Id: result.User.ID,

			Email: result.User.Email,
		},
	}, nil
}
