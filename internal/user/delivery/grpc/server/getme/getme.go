package getme

import (
	"context"

	commonv1 "simora/contract/proto/user/v1/common"
	getmev1 "simora/contract/proto/user/v1/getme"

	"simora/pkg/convertor"
	grpcpkg "simora/pkg/grpc"
)

func (h *Handler) GetMe(
	ctx context.Context,
	_ *getmev1.GetMeRequest,
) (*getmev1.GetMeResponse, error) {
	userID, err := grpcpkg.UserIDFromContext(ctx)
	if err != nil || userID == 0 {
		return nil, grpcpkg.Unauthenticated("authentication required")
	}

	result, err := h.getMeUC.GetMe(
		ctx,
		userID,
	)
	if err != nil {
		return nil, grpcpkg.FromError(err)
	}

	return &getmev1.GetMeResponse{
		Id:          result.ID,
		Email:       convertor.StringPtr(result.Email),
		FirstName:   convertor.StringPtr(result.FirstName),
		LastName:    convertor.StringPtr(result.LastName),
		PhoneNumber: convertor.StringPtr(result.PhoneNumber),
		Tenant: &commonv1.Tenant{
			Id:           result.Tenant.ID,
			Name:         result.Tenant.Name,
			BusinessType: grpcpkg.MapTenantBusinessTypeToProto(result.Tenant.BusinessType),
		},
		Role: &commonv1.Role{
			Id:   result.Role.ID,
			Name: result.Role.Name,
		},
		BusinessCurrency: result.Tenant.Currency,
		BusinessTimezone: result.Tenant.Timezone,
	}, nil
}
