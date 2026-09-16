package grpc

import (
	"testing"

	commonv1 "simora/contract/proto/user/v1/common"
	"simora/internal/user/entity"
)

func TestTenantBusinessTypeProtoMappings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		domain entity.TenantBusinessType
		proto  commonv1.TenantBusinessType
	}{
		{"food and beverage", entity.TenantBusinessFoodAndBeverage, commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_FOOD_AND_BEVERAGE},
		{"retail", entity.TenantBusinessRetail, commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_RETAIL},
		{"education", entity.TenantBusinessEducation, commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_EDUCATION},
		{"healthcare", entity.TenantBusinessHealthcare, commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_HEALTHCARE},
		{"other", entity.TenantBusinessOther, commonv1.TenantBusinessType_TENANT_BUSINESS_TYPE_OTHER},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := MapTenantBusinessTypeToProto(tt.domain); got != tt.proto {
				t.Fatalf("MapTenantBusinessTypeToProto() = %v, want %v", got, tt.proto)
			}

			got, err := MapTenantBusinessTypeFromProto(tt.proto)
			if err != nil || got != tt.domain {
				t.Fatalf("MapTenantBusinessTypeFromProto() = %q, %v; want %q, nil", got, err, tt.domain)
			}
		})
	}
}

func TestTenantBusinessTypeFromProtoRejectsRemovedValues(t *testing.T) {
	t.Parallel()

	for _, value := range []commonv1.TenantBusinessType{6, 11} {
		if _, err := MapTenantBusinessTypeFromProto(value); err == nil {
			t.Fatalf("MapTenantBusinessTypeFromProto(%d) unexpectedly succeeded", value)
		}
	}
}
