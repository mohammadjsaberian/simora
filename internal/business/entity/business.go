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
	Country         *string
	Currency        string
	Timezone        string
	SetupCompleted  bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type BusinessKind string

const (
	BusinessKindRestaurant    BusinessKind = "RESTAURANT"
	BusinessKindCafe          BusinessKind = "CAFE"
	BusinessKindRetail        BusinessKind = "RETAIL"
	BusinessKindManufacturing BusinessKind = "MANUFACTURING"
	BusinessKindOther         BusinessKind = "OTHER"
)

func (k BusinessKind) IsValid() bool {
	switch k {
	case BusinessKindRestaurant,
		BusinessKindCafe,
		BusinessKindRetail,
		BusinessKindManufacturing,
		BusinessKindOther:
		return true
	default:
		return false
	}
}

func (b Business) Kind() BusinessKind {
	if b.BusinessSubtype != nil {
		switch BusinessKind(*b.BusinessSubtype) {
		case BusinessKindRestaurant, BusinessKindCafe, BusinessKindManufacturing:
			return BusinessKind(*b.BusinessSubtype)
		}
	}
	if b.BusinessType == BusinessTypeRetail {
		return BusinessKindRetail
	}
	return BusinessKindOther
}
