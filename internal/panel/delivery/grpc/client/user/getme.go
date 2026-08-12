package user

import (
	"context"
	"simora/pkg/grpc"

	getmev1 "simora/contract/proto/user/v1/getme"

	"simora/internal/panel/param"
)

func (c *Client) GetMe(
	ctx context.Context,
) (
	param.GetMeResponse,
	error,
) {

	resp, err := c.getMeClient.GetMe(
		ctx,
		&getmev1.GetMeRequest{},
	)

	if err != nil {
		return param.GetMeResponse{}, err
	}

	return param.GetMeResponse{
		ID:          resp.GetId(),
		Email:       resp.GetEmail(),
		FirstName:   resp.GetFirstName(),
		LastName:    resp.GetLastName(),
		PhoneNumber: resp.GetPhoneNumber(),

		Tenant: param.Tenant{
			ID:   resp.GetTenant().GetId(),
			Name: resp.GetTenant().GetName(),
			Type: grpc.MapTenantTypeFromGetMeProto(
				resp.GetTenant().GetTenantType(),
			),
		},

		Role: param.Role{
			ID:   resp.GetRole().GetId(),
			Name: resp.GetRole().GetName(),
		},
	}, nil
}
