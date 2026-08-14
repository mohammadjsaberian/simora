package login

import (
	"context"

	loginv1 "simora/contract/proto/user/v1/login"

	loginapp "simora/internal/user/application/login"

	grpcpkg "simora/pkg/grpc"
)

func (h *Handler) Login(
	ctx context.Context,
	req *loginv1.LoginRequest,
) (
	*loginv1.LoginResponse,
	error,
) {
	result, err := h.loginUC.Login(
		ctx,
		loginapp.LoginRequest{
			Email:    req.GetEmail(),
			Password: req.GetPassword(),
		},
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	return &loginv1.LoginResponse{
		Auth: &loginv1.Auth{
			AccessToken:  result.Auth.AccessToken,
			RefreshToken: result.Auth.RefreshToken,
		},
		User: &loginv1.User{
			Id:    result.User.ID,
			Email: result.User.Email,
		},
	}, nil
}
