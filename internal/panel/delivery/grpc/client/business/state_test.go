package business

import (
	"testing"

	"github.com/stretchr/testify/require"

	statev1 "simora/contract/proto/business/v1/state"
)

func TestSnapshotFromProtoKeepsBehaviorProfile(t *testing.T) {
	other := "seasonal permit"
	value := snapshotFromProto(&statev1.BusinessSnapshot{BehaviorProfile: &statev1.BehaviorProfile{
		CostDrivers: []string{"RENT", "OTHER"}, CostDriversOther: &other,
		CostImpactLag: "WEEKS", RepricingLag: "UNDER_ONE_MONTH",
		CapacityFlexibility: "MEDIUM", CriticalResourceDependency: "HIGH",
	}})

	require.Equal(t, []string{"RENT", "OTHER"}, value.BehaviorProfile.CostDrivers)
	require.Equal(t, "seasonal permit", *value.BehaviorProfile.CostDriversOther)
	require.Equal(t, "MEDIUM", value.BehaviorProfile.CapacityFlexibility)
}
