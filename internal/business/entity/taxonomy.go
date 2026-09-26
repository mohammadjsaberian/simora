package entity

import (
	"sort"
	"strings"
)

type TaxonomyType struct {
	Type     BusinessType
	Subtypes []string
}

var businessTaxonomy = []TaxonomyType{
	{BusinessTypeRetail, []string{"FASHION", "GOLD_JEWELRY", "ELECTRONICS", "GROCERY", "BEAUTY", "GENERAL_RETAIL", "OTHER"}},
	{BusinessTypeServices, []string{"PERSONAL_SERVICES", "HOME_SERVICES", "REPAIR_MAINTENANCE", "OTHER"}},
	{BusinessTypeManufacturing, []string{"CONSUMER_GOODS", "INDUSTRIAL_GOODS", "FOOD_PRODUCTION", "OTHER"}},
	{BusinessTypeFoodAndBeverage, []string{"RESTAURANT", "CAFE", "BAKERY", "CATERING", "OTHER"}},
	{BusinessTypeTechnology, []string{"SAAS", "SOFTWARE_SERVICES", "ECOMMERCE_PLATFORM", "OTHER"}},
	{BusinessTypeHealthcare, []string{"CLINIC", "DENTAL", "DIAGNOSTIC", "WELLNESS", "OTHER"}},
	{BusinessTypeEducation, []string{"SCHOOL", "TRAINING_CENTER", "ONLINE_EDUCATION", "PRIVATE_TUTOR", "OTHER"}},
	{BusinessTypeConstruction, []string{"GENERAL_CONTRACTOR", "SPECIALTY_CONTRACTOR", "DESIGN_BUILD", "OTHER"}},
	{BusinessTypeTransportation, []string{"DELIVERY", "FREIGHT", "PASSENGER_TRANSPORT", "OTHER"}},
	{BusinessTypeHospitality, []string{"HOTEL", "GUEST_HOUSE", "EVENT_VENUE", "OTHER"}},
	{BusinessTypeProfessional, []string{"CONSULTING", "LEGAL", "ACCOUNTING", "DESIGN_AGENCY", "OTHER"}},
	{BusinessTypeAgriculture, []string{"FARMING", "LIVESTOCK", "AGRICULTURAL_SERVICES", "OTHER"}},
	{BusinessTypeEntertainmentMedia, []string{"MEDIA_PRODUCTION", "EVENTS", "CREATOR_BUSINESS", "OTHER"}},
	{BusinessTypeOther, []string{"OTHER"}},
}

func BusinessTaxonomy() []TaxonomyType {
	result := make([]TaxonomyType, len(businessTaxonomy))
	for i, item := range businessTaxonomy {
		result[i] = TaxonomyType{Type: item.Type, Subtypes: append([]string(nil), item.Subtypes...)}
	}
	return result
}

func IsValidBusinessSubtype(businessType BusinessType, subtype string) bool {
	subtype = NormalizeBusinessSubtype(subtype)
	for _, item := range businessTaxonomy {
		if item.Type != businessType {
			continue
		}
		for _, allowed := range item.Subtypes {
			if subtype == allowed {
				return true
			}
		}
	}
	return false
}

// NormalizeBusinessSubtype keeps the persisted/API representation stable while
// accepting human-friendly input such as "Training Center" or "training-center".
func NormalizeBusinessSubtype(subtype string) string {
	normalized := strings.ToUpper(strings.TrimSpace(subtype))
	normalized = strings.NewReplacer(" ", "_", "-", "_", "/", "_").Replace(normalized)
	return normalized
}

func ResolveCapabilities(businessType BusinessType, subtype string, model BusinessModel) []BusinessCapability {
	subtype = NormalizeBusinessSubtype(subtype)
	set := map[BusinessCapability]struct{}{}
	add := func(values ...BusinessCapability) {
		for _, value := range values {
			set[value] = struct{}{}
		}
	}

	switch businessType {
	case BusinessTypeRetail:
		add(CapabilityPurchasesFinishedGoods, CapabilityInventoryDependent, CapabilityTransactionBased, CapabilityMarketingDependent)
	case BusinessTypeManufacturing, BusinessTypeAgriculture:
		add(CapabilityUsesRawMaterials, CapabilityCapacityBased, CapabilityInventoryDependent, CapabilityLaborIntensive)
	case BusinessTypeFoodAndBeverage:
		add(CapabilityUsesRawMaterials, CapabilityCapacityBased, CapabilityTransactionBased, CapabilityLaborIntensive, CapabilityMarketingDependent)
	case BusinessTypeHealthcare:
		add(CapabilityUsesConsumables, CapabilityCapacityBased, CapabilityServiceBased, CapabilityBookingBased, CapabilityLaborIntensive)
	case BusinessTypeEducation:
		add(CapabilityCapacityBased, CapabilityServiceBased, CapabilityLaborIntensive)
	case BusinessTypeConstruction, BusinessTypeProfessional:
		add(CapabilityProjectBased, CapabilityServiceBased, CapabilityLaborIntensive)
	case BusinessTypeHospitality, BusinessTypeTransportation, BusinessTypeServices:
		add(CapabilityCapacityBased, CapabilityServiceBased, CapabilityBookingBased)
	case BusinessTypeTechnology:
		add(CapabilityServiceBased, CapabilityMarketingDependent)
	case BusinessTypeEntertainmentMedia:
		add(CapabilityProjectBased, CapabilitySeasonal, CapabilityMarketingDependent)
	}

	switch subtype {
	case "FASHION", "GOLD_JEWELRY", "ELECTRONICS", "GROCERY", "BEAUTY", "GENERAL_RETAIL":
		add(CapabilityPurchasesFinishedGoods, CapabilityInventoryDependent, CapabilityTransactionBased)
	case "SAAS":
		add(CapabilitySubscriptionBased, CapabilityRecurringRevenue)
	case "PRIVATE_TUTOR", "CONSULTING", "LEGAL", "ACCOUNTING", "DESIGN_AGENCY":
		add(CapabilityServiceBased, CapabilityCapacityBased)
	}

	switch model {
	case BusinessModelPhysicalProducts:
		add(CapabilityInventoryDependent, CapabilityTransactionBased)
	case BusinessModelServices:
		add(CapabilityServiceBased, CapabilityCapacityBased)
	case BusinessModelSubscription:
		add(CapabilitySubscriptionBased, CapabilityRecurringRevenue, CapabilityMarketingDependent)
	case BusinessModelProjects:
		add(CapabilityProjectBased, CapabilityLaborIntensive)
	case BusinessModelBooking:
		add(CapabilityBookingBased, CapabilityCapacityBased)
	case BusinessModelMarketplace:
		add(CapabilityTransactionBased, CapabilityMarketingDependent)
	}

	result := make([]BusinessCapability, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}
