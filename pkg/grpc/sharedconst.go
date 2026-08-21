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
	case entity.TenantBusinessEcommerce:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_ECOMMERCE
	case entity.TenantBusinessRetail:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_RETAIL
	case entity.TenantBusinessFoodAndBeverage:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FOOD_AND_BEVERAGE
	case entity.TenantBusinessClothing:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_CLOTHING
	case entity.TenantBusinessFinance:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FINANCE
	case entity.TenantBusinessInsurance:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_INSURANCE
	case entity.TenantBusinessEducation:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_EDUCATION
	case entity.TenantBusinessHealthcare:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_HEALTHCARE
	case entity.TenantBusinessGaming:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_GAMING
	case entity.TenantBusinessMedia:
		return commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_MEDIA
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
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_ECOMMERCE:
		return entity.TenantBusinessEcommerce, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_RETAIL:
		return entity.TenantBusinessRetail, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FOOD_AND_BEVERAGE:
		return entity.TenantBusinessFoodAndBeverage, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_CLOTHING:
		return entity.TenantBusinessClothing, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FINANCE:
		return entity.TenantBusinessFinance, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_INSURANCE:
		return entity.TenantBusinessInsurance, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_EDUCATION:
		return entity.TenantBusinessEducation, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_HEALTHCARE:
		return entity.TenantBusinessHealthcare, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_GAMING:
		return entity.TenantBusinessGaming, nil
	case commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_MEDIA:
		return entity.TenantBusinessMedia, nil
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
