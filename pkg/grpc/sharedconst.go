package grpc

import (
	getmev1 "simora/contract/proto/user/v1/getme"
	registerv1 "simora/contract/proto/user/v1/register"

	"simora/internal/user/entity"
)

func MapTenantTypeToRegisterProto(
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

func MapTenantTypeToGetMeProto(
	t entity.TenantType,
) getmev1.TenantType {

	switch t {

	case entity.GameTenant:
		return getmev1.TenantType_TENANT_TYPE_GAME

	case entity.AppTenant:
		return getmev1.TenantType_TENANT_TYPE_APP

	default:
		return getmev1.TenantType_TENANT_TYPE_UNSPECIFIED
	}
}

func MapTenantTypeFromGetMeProto(
	t getmev1.TenantType,
) string {

	switch t {
	case getmev1.TenantType_TENANT_TYPE_GAME:
		return "game"

	case getmev1.TenantType_TENANT_TYPE_APP:
		return "app"

	default:
		return ""
	}
}
