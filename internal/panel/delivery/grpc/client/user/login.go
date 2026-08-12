package user

import (
	"context"
	"log"

	loginv1 "simora/contract/proto/user/v1/login"

	"simora/internal/panel/param"
)

func (c *Client) Login(
	ctx context.Context,
	req param.LoginRequest,
) (
	param.LoginResponse,
	error,
) {

	resp, err := c.loginClient.Login(
		ctx,
		&loginv1.LoginRequest{

			Email: req.Email,

			Password: req.Password,
		},
	)

	if err != nil {

		log.Printf(
			"gRPC Login error: %v",
			err,
		)

		return param.LoginResponse{}, err
	}

	return param.LoginResponse{

		Auth: param.Auth{

			AccessToken: resp.GetAuth().GetAccessToken(),

			RefreshToken: resp.GetAuth().GetRefreshToken(),
		},

		User: param.User{

			ID: resp.GetUser().GetId(),

			Email: resp.GetUser().GetEmail(),
		},
	}, nil
}
