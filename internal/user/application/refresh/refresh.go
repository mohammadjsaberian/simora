package refresh

import (
	"context"
	"simora/pkg/auth"
	"simora/pkg/richerror"
)

func (s *Service) Refresh(
	ctx context.Context,
	req Request,
) (Response, error) {

	claims, err := s.authService.Parse(
		req.RefreshToken,
	)

	if err != nil {
		return Response{}, richerror.ErrInvalidRefreshToken
	}

	if claims.Type != auth.RefreshToken {
		return Response{}, richerror.ErrInvalidRefreshToken
	}

	u, err := s.userService.GetByID(
		ctx,
		claims.UserID,
	)

	if err != nil {
		return Response{}, err
	}

	pair, err := s.authService.GeneratePair(
		u.ID,
		u.TenantID,
		u.RoleID,
	)

	if err != nil {
		return Response{}, err
	}

	return Response{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
	}, nil
}
