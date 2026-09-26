package entity

import "testing"

func TestTenantBusinessTypeIsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value TenantBusinessType
		valid bool
	}{
		{name: "food and beverage", value: TenantBusinessFoodAndBeverage, valid: true},
		{name: "retail", value: TenantBusinessRetail, valid: true},
		{name: "education", value: TenantBusinessEducation, valid: true},
		{name: "healthcare", value: TenantBusinessHealthcare, valid: true},
		{name: "other", value: TenantBusinessOther, valid: true},
		{name: "restaurant", value: "restaurant", valid: false},
		{name: "saas", value: "saas", valid: false},
		{name: "service", value: "service", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.value.IsValid(); got != tt.valid {
				t.Fatalf("IsValid() = %v, want %v", got, tt.valid)
			}
		})
	}
}
