package entity

import "time"

type BusinessType string

const (
	BusinessTypeRetail          BusinessType = "RETAIL"
	BusinessTypeFoodAndBeverage BusinessType = "FOOD_AND_BEVERAGE"
	BusinessTypeEducation       BusinessType = "EDUCATION"
	BusinessTypeHealthcare      BusinessType = "HEALTHCARE"
	BusinessTypeOther           BusinessType = "OTHER"
)

func (b BusinessType) IsValid() bool {
	switch b {
	case BusinessTypeRetail,
		BusinessTypeFoodAndBeverage,
		BusinessTypeEducation,
		BusinessTypeHealthcare,
		BusinessTypeOther:
		return true
	default:
		return false
	}
}

type Business struct {
	ID              uint64
	TenantID        uint64
	Name            string
	BusinessType    BusinessType
	BusinessSubtype *string
	Description     *string
	Currency        string
	Timezone        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
