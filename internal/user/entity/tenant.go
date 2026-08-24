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
	TenantBusinessEcommerce       TenantBusinessType = "ecommerce"
	TenantBusinessRetail          TenantBusinessType = "retail"
	TenantBusinessFoodAndBeverage TenantBusinessType = "food_and_beverage"
	TenantBusinessClothing        TenantBusinessType = "clothing"
	TenantBusinessFinance         TenantBusinessType = "finance"
	TenantBusinessInsurance       TenantBusinessType = "insurance"
	TenantBusinessEducation       TenantBusinessType = "education"
	TenantBusinessHealthcare      TenantBusinessType = "healthcare"
	TenantBusinessGaming          TenantBusinessType = "gaming"
	TenantBusinessMedia           TenantBusinessType = "media"
	TenantBusinessOther           TenantBusinessType = "other"
)

func (t TenantBusinessType) IsValid() bool {
	switch t {
	case TenantBusinessEcommerce,
		TenantBusinessRetail,
		TenantBusinessFoodAndBeverage,
		TenantBusinessClothing,
		TenantBusinessFinance,
		TenantBusinessInsurance,
		TenantBusinessEducation,
		TenantBusinessHealthcare,
		TenantBusinessGaming,
		TenantBusinessMedia,
		TenantBusinessOther:
		return true
	default:
		return false
	}
}
