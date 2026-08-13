package server

import (
	"context"
	grpcmapper "simora/pkg/grpc"

	commonv1 "simora/contract/proto/user/v1/common"
	getmev1 "simora/contract/proto/user/v1/getme"

	"simora/pkg/convertor"
)

func (s *Server) GetMe(
	ctx context.Context,
	_ *getmev1.GetMeRequest,
) (
	*getmev1.GetMeResponse,
	error,
) {
	userID, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, s.grpcError(err)
	}

	result, err := s.getMeUC.GetMe(ctx, userID)
	if err != nil {
		return nil, s.grpcError(err)
	}

	return &getmev1.GetMeResponse{
		Id:          result.ID,
		Email:       convertor.StringPtr(result.Email),
		FirstName:   convertor.StringPtr(result.FirstName),
		LastName:    convertor.StringPtr(result.LastName),
		PhoneNumber: convertor.StringPtr(result.PhoneNumber),

		Tenant: &commonv1.Tenant{
			Id:   result.Tenant.ID,
			Name: result.Tenant.Name,
			BusinessType: grpcmapper.MapTenantBusinessTypeToProto(
				result.Tenant.BusinessType,
			),
		},

		Role: &commonv1.Role{
			Id:   result.Role.ID,
			Name: result.Role.Name,
		},
	}, nil
}
