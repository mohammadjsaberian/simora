package entity_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"simora/internal/business/entity"
)

func TestBusinessTaxonomyAndSubtypeRelationship(t *testing.T) {
	for _, item := range entity.BusinessTaxonomy() {
		require.True(t, item.Type.IsValid())
		require.NotEmpty(t, item.Subtypes)
		for _, subtype := range item.Subtypes {
			require.True(t, entity.IsValidBusinessSubtype(item.Type, subtype))
		}
	}
	require.False(t, entity.IsValidBusinessSubtype(entity.BusinessTypeRetail, "RESTAURANT"))
	require.True(t, entity.IsValidBusinessSubtype(entity.BusinessTypeRetail, "FASHION"))
	require.True(t, entity.IsValidBusinessSubtype(entity.BusinessTypeRetail, "GOLD_JEWELRY"))
}

func TestCapabilityResolutionMatchesBusinessReality(t *testing.T) {
	contains := func(values []entity.BusinessCapability, wanted entity.BusinessCapability) bool {
		for _, value := range values {
			if value == wanted {
				return true
			}
		}
		return false
	}
	restaurant := entity.ResolveCapabilities(entity.BusinessTypeFoodAndBeverage, "RESTAURANT", entity.BusinessModelPhysicalProducts)
	require.True(t, contains(restaurant, entity.CapabilityUsesRawMaterials))
	require.True(t, contains(restaurant, entity.CapabilityCapacityBased))

	fashion := entity.ResolveCapabilities(entity.BusinessTypeRetail, "FASHION", entity.BusinessModelPhysicalProducts)
	require.True(t, contains(fashion, entity.CapabilityPurchasesFinishedGoods))
	require.False(t, contains(fashion, entity.CapabilityUsesRawMaterials))

	education := entity.ResolveCapabilities(entity.BusinessTypeEducation, "TRAINING_CENTER", entity.BusinessModelServices)
	require.True(t, contains(education, entity.CapabilityServiceBased))
	require.True(t, contains(education, entity.CapabilityCapacityBased))

	saas := entity.ResolveCapabilities(entity.BusinessTypeTechnology, "SAAS", entity.BusinessModelSubscription)
	require.True(t, contains(saas, entity.CapabilitySubscriptionBased))
	require.True(t, contains(saas, entity.CapabilityRecurringRevenue))
}
