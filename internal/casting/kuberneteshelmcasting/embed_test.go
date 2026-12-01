package kuberneteshelmcasting

import (
	"bytes"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/api/v1alpha1/installation"
	"github.com/signoz/foundry/internal/domain"
	"github.com/signoz/foundry/internal/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotEmptyAndValid(t *testing.T) {
	templates := map[string]*domain.Template{
		"valuesV0151xYAMLTemplate": valuesV0151xYAMLTemplate,
		"valuesV100YAMLTemplate":   valuesV100YAMLTemplate,
		"mcpValuesYAMLTemplate":    mcpValuesYAMLTemplate,
	}

	data := *installation.Default(&installation.Casting{})

	for name, tmpl := range templates {
		assert.NotEmpty(t, tmpl, "%s should not be empty", name)
		buf := bytes.NewBuffer(nil)
		err := tmpl.Execute(buf, data)
		assert.NoError(t, err, "error executing %s", name)
		assert.NotEmpty(t, buf.String(), "%s output should not be empty", name)
	}
}

func TestForgeValues(t *testing.T) {
	for _, test := range []struct {
		name        string
		version     string
		pass        bool
		expectedKey string
	}{
		{"ChartVersionLatest_Valid", "latest", true, "keeper.enabled"},
		{"ChartVersionAtFloor_Valid", "1.0.0", true, "keeper.enabled"},
		{"ChartVersionBelowFloor_Valid", "0.151.0", true, "clickhouse.zookeeper.enabled"},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := installation.Default(&installation.Casting{})
			config.Metadata.Annotations = map[string]string{installation.HelmChartVersion.Key: test.version}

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

func TestEnrichStatus(t *testing.T) {
	for _, test := range []struct {
		name              string
		kind              v1alpha1.MoldingKind
		mutate            func(config *installation.Casting)
		pass              bool
		expectedClient    []string
		expectedRaft      []string
		expectedErrorType int
	}{
		{
			name: "KeeperClickhouseKeeper_Valid",
			kind: v1alpha1.MoldingKindTelemetryKeeper,
			mutate: func(config *installation.Casting) {
				config.Spec.TelemetryKeeper.Spec.Cluster.Replicas = v1alpha1.IntPtr(3)
			},
			pass:           true,
			expectedClient: []string{"tcp://keeper-signoz-telemetrykeeper:2181", "tcp://chk-signoz-telemetrykeeper-cluster-0-1:2181", "tcp://chk-signoz-telemetrykeeper-cluster-0-2:2181"},
			expectedRaft:   []string{"tcp://chk-signoz-telemetrykeeper-cluster-0-0:9444", "tcp://chk-signoz-telemetrykeeper-cluster-0-1:9444", "tcp://chk-signoz-telemetrykeeper-cluster-0-2:9444"},
		},
		{
			name: "KeeperZookeeper_Valid",
			kind: v1alpha1.MoldingKindTelemetryKeeper,
			mutate: func(config *installation.Casting) {
				config.Spec.TelemetryKeeper.Kind = installation.TelemetryKeeperKindZookeeper
			},
			pass:           true,
			expectedClient: []string{"tcp://signoz-telemetrykeeper-zookeeper-0:2181"},
			expectedRaft:   []string{"tcp://signoz-telemetrykeeper-zookeeper-0:2888"},
		},
		{
			name: "LegacyKeeperClickhouseKeeper_Invalid",
			kind: v1alpha1.MoldingKindTelemetryKeeper,
			mutate: func(config *installation.Casting) {
				config.Metadata.Annotations = map[string]string{installation.HelmChartVersion.Key: "0.151.0"}
			},
			pass:              false,
			expectedErrorType: errors.TypeUnsupported.ExitCode(),
		},
		{
			name: "TelemetryStoreNameTooLong_Invalid",
			kind: v1alpha1.MoldingKindTelemetryStore,
			mutate: func(config *installation.Casting) {
				config.Metadata.Name = "signoz-prod"
			},
			pass:              false,
			expectedErrorType: errors.TypeInvalidInput.ExitCode(),
		},
		{
			name: "MigratorNameTooLong_Invalid",
			kind: v1alpha1.MoldingKindTelemetryStore,
			mutate: func(config *installation.Casting) {
				config.Metadata.Name = "signoz-observability-production-01"
				config.Spec.TelemetryStore.Spec.Enabled = v1alpha1.BoolPtr(false)
			},
			pass:              false,
			expectedErrorType: errors.TypeInvalidInput.ExitCode(),
		},
		{
			name: "LegacyNameTooLong_Valid",
			kind: v1alpha1.MoldingKindTelemetryStore,
			mutate: func(config *installation.Casting) {
				config.Metadata.Name = "signoz-prod"
				config.Metadata.Annotations = map[string]string{installation.HelmChartVersion.Key: "0.151.0"}
			},
			pass: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := installation.Default(&installation.Casting{})
			test.mutate(config)

			err := newHelmMoldingEnricher(config).EnrichStatus(t.Context(), test.kind, config)

			if !test.pass {
				require.Error(t, err)
				assert.Equal(t, test.expectedErrorType, errors.ExitCode(err))

				return
			}

			require.NoError(t, err)

			if test.kind == v1alpha1.MoldingKindTelemetryKeeper {
				assert.Equal(t, test.expectedClient, config.Spec.TelemetryKeeper.Status.Addresses.Client)
				assert.Equal(t, test.expectedRaft, config.Spec.TelemetryKeeper.Status.Addresses.Raft)
			}
		})
	}
}
