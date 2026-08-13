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
	TenantBusinessEcommerce  TenantBusinessType = "ecommerce"
	TenantBusinessRetail     TenantBusinessType = "retail"
	TenantBusinessRestaurant TenantBusinessType = "restaurant"
	TenantBusinessService    TenantBusinessType = "service"
	TenantBusinessFinance    TenantBusinessType = "finance"
	TenantBusinessInsurance  TenantBusinessType = "insurance"
	TenantBusinessEducation  TenantBusinessType = "education"
	TenantBusinessHealthcare TenantBusinessType = "healthcare"
	TenantBusinessGaming     TenantBusinessType = "gaming"
	TenantBusinessMedia      TenantBusinessType = "media"
	TenantBusinessSaaS       TenantBusinessType = "saas"
	TenantBusinessOther      TenantBusinessType = "other"
)

func (t TenantBusinessType) IsValid() bool {
	switch t {
	case TenantBusinessEcommerce,
		TenantBusinessRetail,
		TenantBusinessRestaurant,
		TenantBusinessService,
		TenantBusinessFinance,
		TenantBusinessInsurance,
		TenantBusinessEducation,
		TenantBusinessHealthcare,
		TenantBusinessGaming,
		TenantBusinessMedia,
		TenantBusinessSaaS,
		TenantBusinessOther:
		return true
	default:
		return false
	}
}
