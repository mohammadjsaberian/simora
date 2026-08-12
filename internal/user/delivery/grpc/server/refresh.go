package server

import (
	"context"

	refreshv1 "simora/contract/proto/user/v1/refresh"

	refreshapp "simora/internal/user/application/refresh"
)

func (s *Server) Refresh(
	ctx context.Context,
	req *refreshv1.RefreshRequest,
) (*refreshv1.RefreshResponse, error) {

	resp, err := s.refreshUC.Refresh(
		ctx,
		refreshapp.Request{
			RefreshToken: req.RefreshToken,
		},
	)

	if err != nil {
		return nil, err
	}

	return &refreshv1.RefreshResponse{

		AccessToken: resp.AccessToken,

		RefreshToken: resp.RefreshToken,
	}, nil
}
