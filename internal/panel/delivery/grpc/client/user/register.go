package user

import (
	"context"
	"log"
	"simora/internal/user/entity"

	registerv1 "simora/contract/proto/user/v1/register"

	"simora/internal/panel/param"
	grpcmapper "simora/pkg/grpc"
)

func (c *Client) Register(
	ctx context.Context,
	req param.RegisterRequest,
) (
	param.RegisterResponse,
	error,
) {
	businessType := entity.TenantBusinessType(req.TenantType)

	resp, err := c.registerClient.Register(
		ctx,
		&registerv1.RegisterRequest{
			TenantName: req.TenantName,
			BusinessType: grpcmapper.MapTenantBusinessTypeToProto(
				businessType,
			),
			Email:    req.Email,
			Password: req.Password,
		},
	)

	if err != nil {
		log.Printf("gRPC Register error: %v", err)

		return param.RegisterResponse{}, err
	}

	tenantType, err := grpcmapper.MapTenantBusinessTypeFromProto(
		resp.GetTenant().GetBusinessType(),
	)
	if err != nil {
		return param.RegisterResponse{}, err
	}

	return param.RegisterResponse{
		Auth: param.Auth{
			AccessToken:  resp.GetAuth().GetAccessToken(),
			RefreshToken: resp.GetAuth().GetRefreshToken(),
		},

		User: param.User{
			ID:    resp.GetUser().GetId(),
			Email: resp.GetUser().GetEmail(),
		},

		Tenant: param.Tenant{
			ID:           resp.GetTenant().GetId(),
			Name:         resp.GetTenant().GetName(),
			BusinessType: string(tenantType),
		},
	}, nil
}
