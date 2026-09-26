package user

import (
	"context"

	getmev1 "simora/contract/proto/user/v1/getme"

	"simora/internal/panel/param"
	grpcmapper "simora/pkg/grpc"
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

	businessType, err := grpcmapper.MapTenantBusinessTypeFromProto(
		resp.GetTenant().GetBusinessType(),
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
			ID:           resp.GetTenant().GetId(),
			Name:         resp.GetTenant().GetName(),
			BusinessType: string(businessType),
		},

		Role: param.Role{
			ID:   resp.GetRole().GetId(),
			Name: resp.GetRole().GetName(),
		},
		BusinessCurrency: resp.GetBusinessCurrency(),
		BusinessTimezone: resp.GetBusinessTimezone(),
	}, nil
}
