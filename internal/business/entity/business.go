package entity

import "time"

type BusinessType string

const (
	BusinessTypeRetail             BusinessType = "RETAIL"
	BusinessTypeServices           BusinessType = "SERVICES"
	BusinessTypeManufacturing      BusinessType = "MANUFACTURING"
	BusinessTypeFoodAndBeverage    BusinessType = "FOOD_AND_BEVERAGE"
	BusinessTypeTechnology         BusinessType = "TECHNOLOGY"
	BusinessTypeHealthcare         BusinessType = "HEALTHCARE"
	BusinessTypeEducation          BusinessType = "EDUCATION"
	BusinessTypeConstruction       BusinessType = "CONSTRUCTION"
	BusinessTypeTransportation     BusinessType = "TRANSPORTATION"
	BusinessTypeHospitality        BusinessType = "HOSPITALITY"
	BusinessTypeProfessional       BusinessType = "PROFESSIONAL_SERVICES"
	BusinessTypeAgriculture        BusinessType = "AGRICULTURE"
	BusinessTypeEntertainmentMedia BusinessType = "ENTERTAINMENT_MEDIA"
	BusinessTypeOther              BusinessType = "OTHER"
)

func (b BusinessType) IsValid() bool {
	switch b {
	case BusinessTypeRetail,
		BusinessTypeServices,
		BusinessTypeManufacturing,
		BusinessTypeFoodAndBeverage,
		BusinessTypeTechnology,
		BusinessTypeEducation,
		BusinessTypeHealthcare,
		BusinessTypeConstruction,
		BusinessTypeTransportation,
		BusinessTypeHospitality,
		BusinessTypeProfessional,
		BusinessTypeAgriculture,
		BusinessTypeEntertainmentMedia,
		BusinessTypeOther:
		return true
	default:
		return false
	}
}

type BusinessModel string

const (
	BusinessModelPhysicalProducts BusinessModel = "PHYSICAL_PRODUCTS"
	BusinessModelServices         BusinessModel = "SERVICES"
	BusinessModelSubscription     BusinessModel = "SUBSCRIPTION"
	BusinessModelProjects         BusinessModel = "PROJECTS_CONTRACTS"
	BusinessModelBooking          BusinessModel = "BOOKING_SESSION"
	BusinessModelMarketplace      BusinessModel = "MARKETPLACE"
	BusinessModelMixed            BusinessModel = "MIXED"
	BusinessModelOther            BusinessModel = "OTHER"
)

func (m BusinessModel) IsValid() bool {
	switch m {
	case BusinessModelPhysicalProducts, BusinessModelServices, BusinessModelSubscription,
		BusinessModelProjects, BusinessModelBooking, BusinessModelMarketplace,
		BusinessModelMixed, BusinessModelOther:
		return true
	default:
		return false
	}
}

type OfferingGranularity string

const (
	OfferingGranularityCategory    OfferingGranularity = "CATEGORY"
	OfferingGranularityDetailed    OfferingGranularity = "DETAILED"
	OfferingGranularityMixed       OfferingGranularity = "MIXED"
	OfferingGranularityImportReady OfferingGranularity = "IMPORT_READY"
)

func (g OfferingGranularity) IsValid() bool {
	switch g {
	case OfferingGranularityCategory, OfferingGranularityDetailed,
		OfferingGranularityMixed, OfferingGranularityImportReady:
		return true
	default:
		return false
	}
}

type BusinessCapability string

const (
	CapabilityUsesRawMaterials       BusinessCapability = "USES_RAW_MATERIALS"
	CapabilityPurchasesFinishedGoods BusinessCapability = "PURCHASES_FINISHED_GOODS"
	CapabilityUsesConsumables        BusinessCapability = "USES_CONSUMABLES"
	CapabilityCapacityBased          BusinessCapability = "CAPACITY_BASED"
	CapabilityInventoryDependent     BusinessCapability = "INVENTORY_DEPENDENT"
	CapabilityLaborIntensive         BusinessCapability = "LABOR_INTENSIVE"
	CapabilitySubscriptionBased      BusinessCapability = "SUBSCRIPTION_BASED"
	CapabilityRecurringRevenue       BusinessCapability = "RECURRING_REVENUE"
	CapabilityTransactionBased       BusinessCapability = "TRANSACTION_BASED"
	CapabilityProjectBased           BusinessCapability = "PROJECT_BASED"
	CapabilityBookingBased           BusinessCapability = "BOOKING_BASED"
	CapabilitySeasonal               BusinessCapability = "SEASONAL"
	CapabilityMarketingDependent     BusinessCapability = "MARKETING_DEPENDENT"
	CapabilityServiceBased           BusinessCapability = "SERVICE_BASED"
)

type Business struct {
	ID              uint64
	TenantID        uint64
	Name            string
	BusinessType    BusinessType
	BusinessSubtype *string
	BusinessModel   BusinessModel
	Granularity     OfferingGranularity
	Description     *string
	Country         *string
	Stage           *string
	ApproximateSize *string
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
	if b.BusinessType == BusinessTypeManufacturing {
		return BusinessKindManufacturing
	}
	return BusinessKindOther
}
