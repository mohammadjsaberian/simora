package grpc

import (
	commonv1 "simora/contract/proto/user/v1/common"

	"simora/internal/user/entity"

	"simora/pkg/richerror"
	"simora/pkg/richerror/constant"
)

func MapTenantBusinessTypeToProto(
	t entity.TenantBusinessType,
) commonv1.TenantBusinessType {
	switch t {
	case entity.TenantBusinessRetail:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_RETAIL
	case entity.TenantBusinessFoodAndBeverage:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FOOD_AND_BEVERAGE
	case entity.TenantBusinessEducation:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_EDUCATION
	case entity.TenantBusinessHealthcare:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_HEALTHCARE
	case entity.TenantBusinessOther:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_OTHER
	default:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_UNSPECIFIED
	}
}

func MapTenantBusinessTypeFromProto(
	t commonv1.TenantBusinessType,
) (entity.TenantBusinessType, error) {
	switch t {

	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_RETAIL:
		return entity.TenantBusinessRetail, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FOOD_AND_BEVERAGE:
		return entity.TenantBusinessFoodAndBeverage, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_EDUCATION:
		return entity.TenantBusinessEducation, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_HEALTHCARE:
		return entity.TenantBusinessHealthcare, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_OTHER:
		return entity.TenantBusinessOther, nil
	default:
		return "",
			richerror.New(
				"grpc.MapTenantBusinessTypeFromProto",
			).
				WithKind(richerror.KindInvalid).
				WithMessage(constant.ErrInvalidTenantBusinessType)
	}
}
