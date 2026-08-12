package user

import (
	"context"
	"log"

	registerv1 "simora/contract/proto/user/v1/register"

	"simora/internal/panel/param"
)

func (c *Client) Register(
	ctx context.Context,
	req param.RegisterRequest,
) (
	param.RegisterResponse,
	error,
) {

	resp, err := c.registerClient.Register(
		ctx,
		&registerv1.RegisterRequest{
			TenantName: req.TenantName,
			TenantType: mapTenantType(req.TenantType),
			Email:      req.Email,
			Password:   req.Password,
		},
	)

	if err != nil {
		log.Printf("gRPC Register error: %v", err)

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
			ID:   resp.GetTenant().GetId(),
			Name: resp.GetTenant().GetName(),
			Type: mapTenantTypeReverse(
				resp.GetTenant().GetType(),
			),
		},
	}, nil
}

func mapTenantType(
	t string,
) registerv1.TenantType {

	switch t {

	case "game":
		return registerv1.TenantType_TENANT_TYPE_GAME

	case "app":
		return registerv1.TenantType_TENANT_TYPE_APP

	default:
		return registerv1.TenantType_TENANT_TYPE_UNSPECIFIED
	}
}

func mapTenantTypeReverse(
	t registerv1.TenantType,
) string {

	switch t {

	case registerv1.TenantType_TENANT_TYPE_GAME:
		return "game"

	case registerv1.TenantType_TENANT_TYPE_APP:
		return "app"

	default:
		return ""
	}
}
