package server

import (
	"context"
	getmev1 "simora/contract/proto/user/v1/getme"
	sharedconst "simora/pkg/grpc"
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

	phoneNumber := ""

	if result.PhoneNumber != nil {
		phoneNumber = *result.PhoneNumber
	}

	return &getmev1.GetMeResponse{

		Id: result.ID,

		Email: result.Email,

		FirstName: result.FirstName,

		LastName: result.LastName,

		PhoneNumber: phoneNumber,

		Tenant: &getmev1.Tenant{

			Id: result.Tenant.ID,

			Name: result.Tenant.Name,

			TenantType: sharedconst.MapTenantTypeToGetMeProto(result.Tenant.Type),
		},

		Role: &getmev1.Role{

			Id: result.Role.ID,

			Name: result.Role.Name,
		},
	}, nil
}
