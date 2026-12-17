package kuberneteshelmcasting

import (
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/signoz/foundry/api/v1alpha1/installation"
	"github.com/signoz/foundry/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForgeValues(t *testing.T) {
	for _, test := range []struct {
		name        string
		version     string
		keeper      installation.TelemetryKeeperKind
		pass        bool
		expectedKey string
	}{
		{"ChartVersionLatest_Valid", "latest", installation.TelemetryKeeperKindClickhouseKeeper, true, "keeper.enabled"},
		{"ChartVersionAtFloor_Valid", "1.0.0", installation.TelemetryKeeperKindClickhouseKeeper, true, "keeper.enabled"},
		{"ChartVersionBelowFloor_Valid", "0.151.0", installation.TelemetryKeeperKindZookeeper, true, "clickhouse.zookeeper.enabled"},
		{"ChartVersionBelowFloorClickhouseKeeper_Invalid", "0.151.0", installation.TelemetryKeeperKindClickhouseKeeper, false, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := installation.Default(&installation.Casting{})
			config.Metadata.Annotations = map[string]string{installation.HelmChartVersion.Key: test.version}
			config.Spec.TelemetryKeeper.Kind = test.keeper

			materials, err := New(slog.New(slog.DiscardHandler)).Forge(t.Context(), *config, "")

			if !test.pass {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			require.Len(t, materials, 1)
			assert.Equal(t, filepath.Join("deployment", "values.yaml"), materials[0].Path())

			values, ok := materials[0].(domain.StructuredMaterial)
			require.True(t, ok)

			_, err = values.GetBytes(test.expectedKey)
			assert.NoError(t, err)
		})
	}
}
