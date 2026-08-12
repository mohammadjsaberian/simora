package user

import (
	"context"
	"simora/internal/panel/param"

	refreshv1 "simora/contract/proto/user/v1/refresh"
)

func (c *Client) Refresh(
	ctx context.Context,
	refreshToken string,
) (param.RefreshResponse, error) {

	resp, err := c.refreshClient.Refresh(
		ctx,
		&refreshv1.RefreshRequest{
			RefreshToken: refreshToken,
		},
	)

	if err != nil {
		return param.RefreshResponse{}, err
	}

	return param.RefreshResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}, nil
}
