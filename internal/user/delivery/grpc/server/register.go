package server

import (
	"context"
	"simora/internal/user/application/register"
	sharedconst "simora/pkg/grpc"

	registerv1 "simora/contract/proto/user/v1/register"

	"simora/internal/user/entity"
	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func (s *Server) Register(
	ctx context.Context,
	req *registerv1.RegisterRequest,
) (
	*registerv1.RegisterResponse,
	error,
) {

	tenantType, err := mapTenantType(
		req.GetTenantType(),
	)

	if err != nil {
		return nil, s.grpcError(err)
	}

	result, err := s.registerUC.Register(
		ctx,
		register.RegisterRequest{
			TenantName: req.GetTenantName(),
			TenantType: tenantType,
			Email:      req.GetEmail(),
			Password:   req.GetPassword(),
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
			Email: result.User.Email,
		},

		Tenant: &registerv1.Tenant{
			Id:   result.Tenant.ID,
			Name: result.Tenant.Name,
			Type: sharedconst.MapTenantTypeToRegisterProto(result.Tenant.Type),
		},
	}, nil
}

func mapTenantType(
	t registerv1.TenantType,
) (entity.TenantType, error) {

	switch t {

	case registerv1.TenantType_TENANT_TYPE_GAME:
		return entity.GameTenant, nil

	case registerv1.TenantType_TENANT_TYPE_APP:
		return entity.AppTenant, nil

	default:
		return "",
			richerror.New(
				"UserGrpc.Register.mapTenantType",
			).
				WithKind(richerror.KindInvalid).
				WithMessage(constant.ErrTenantTypeNotFound)
	}
}

func mapTenantTypeReverse(
	t entity.TenantType,
) registerv1.TenantType {

	switch t {

	case entity.GameTenant:
		return registerv1.TenantType_TENANT_TYPE_GAME

	case entity.AppTenant:
		return registerv1.TenantType_TENANT_TYPE_APP

	default:
		return registerv1.TenantType_TENANT_TYPE_UNSPECIFIED
	}
}
