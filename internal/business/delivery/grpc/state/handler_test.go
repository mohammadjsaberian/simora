package state

import (
	"testing"

	"github.com/stretchr/testify/require"

	stateapp "simora/internal/business/application/state"
	"simora/internal/business/entity"
)

func TestSnapshotToProtoExposesBehaviorProfile(t *testing.T) {
	other := "seasonal permit"
	value := snapshotToProto(&stateapp.Snapshot{Behavior: entity.BusinessBehaviorProfile{
		CostDrivers: []string{"RENT", "OTHER"}, CostDriversOther: &other,
		CostImpactLag: "WEEKS", RepricingLag: "UNDER_ONE_MONTH",
		CapacityFlexibility: "MEDIUM", CriticalResourceDependency: "HIGH",
	}})

	require.Equal(t, []string{"RENT", "OTHER"}, value.GetBehaviorProfile().GetCostDrivers())
	require.Equal(t, "seasonal permit", value.GetBehaviorProfile().GetCostDriversOther())
	require.Equal(t, "UNDER_ONE_MONTH", value.GetBehaviorProfile().GetRepricingLag())
	require.Equal(t, "HIGH", value.GetBehaviorProfile().GetCriticalResourceDependency())
}
