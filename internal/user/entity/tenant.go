package entity

import "time"

type Tenant struct {
	ID           uint64
	Name         string
	BusinessType TenantBusinessType
	Status       string
	CreatedAt    time.Time
}

type TenantBusinessType string

const (
	TenantBusinessRetail          TenantBusinessType = "retail"
	TenantBusinessFoodAndBeverage TenantBusinessType = "food_and_beverage"
	TenantBusinessEducation       TenantBusinessType = "education"
	TenantBusinessHealthcare      TenantBusinessType = "healthcare"
	TenantBusinessOther           TenantBusinessType = "other"
)

func (t TenantBusinessType) IsValid() bool {
	switch t {
	case TenantBusinessRetail,
		TenantBusinessFoodAndBeverage,
		TenantBusinessEducation,
		TenantBusinessHealthcare,
		TenantBusinessOther:
		return true
	default:
		return false
	}
}
