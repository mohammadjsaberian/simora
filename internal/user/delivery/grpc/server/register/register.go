package register

import (
	"context"
	commonv1 "simora/contract/proto/user/v1/common"

	registerv1 "simora/contract/proto/user/v1/register"

	registerapp "simora/internal/user/application/register"

	grpcmapper "simora/pkg/grpc"
)

func (h *Handler) Register(
	ctx context.Context,
	req *registerv1.RegisterRequest,
) (
	*registerv1.RegisterResponse,
	error,
) {
	businessType, err := grpcmapper.MapTenantBusinessTypeFromProto(
		req.GetBusinessType(),
	)
	if err != nil {
		return nil, grpcmapper.FromError(err)
	}

	result, err := h.registerUC.Register(
		ctx,
		registerapp.RegisterRequest{
			TenantName:   req.GetTenantName(),
			BusinessType: businessType,
			Email:        req.GetEmail(),
			Password:     req.GetPassword(),
		},
	)
	if err != nil {
		return nil, grpcmapper.FromError(err)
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
			BusinessType: grpcmapper.MapTenantBusinessTypeToProto(
				result.Tenant.BusinessType,
			),
		},
	}, nil
}
