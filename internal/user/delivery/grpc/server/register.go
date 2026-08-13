package server

import (
	"context"

	commonv1 "simora/contract/proto/user/v1/common"
	registerv1 "simora/contract/proto/user/v1/register"

	"simora/internal/user/application/register"
)

func (s *Server) Register(
	ctx context.Context,
	req *registerv1.RegisterRequest,
) (
	*registerv1.RegisterResponse,
	error,
) {
	businessType, err := mapTenantBusinessType(
		req.GetBusinessType(),
	)
	if err != nil {
		return nil, s.grpcError(err)
	}

	result, err := s.registerUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName:   req.GetTenantName(),
			BusinessType: businessType,
			Email:        req.GetEmail(),
			Password:     req.GetPassword(),
		},
	)
	if err != nil {
		return nil, s.grpcError(err)
	}

	return &registerv1.RegisterResponse{
		Auth: &registerv1.Auth{
			AccessToken:  result.Auth.AccessToken,
			RefreshToken: result.Auth.RefreshToken,
		},

		User: &registerv1.User{
			Id:    result.User.ID,
			Email: &result.User.Email,
		},

		Tenant: &commonv1.Tenant{
			Id:   result.Tenant.ID,
			Name: result.Tenant.Name,
			BusinessType: mapTenantBusinessTypeToProto(
				result.Tenant.BusinessType,
			),
		},
	}, nil
}
