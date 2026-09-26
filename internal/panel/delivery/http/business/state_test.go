package business

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"simora/internal/panel/param"
)

func TestNormalizeSnapshotCollectionsSerializesEmptyArrays(t *testing.T) {
	snapshot := param.BusinessSnapshot{}
	normalizeSnapshotCollections(&snapshot)

	encoded, err := json.Marshal(snapshot)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(encoded, &payload))

	for _, key := range []string{"capabilities", "offeringGroups", "offerings", "categoryEconomics", "observations"} {
		require.Equal(t, []any{}, payload[key], key)
	}
	behavior := payload["behaviorProfile"].(map[string]any)
	require.Equal(t, []any{}, behavior["costDrivers"])
	quality := payload["quality"].(map[string]any)
	require.Equal(t, []any{}, quality["recommendations"])
	monthly := payload["monthly"].(map[string]any)
	require.Equal(t, []any{}, monthly["missing"])
	require.Equal(t, []any{}, payload["monthlyHistory"])
}
