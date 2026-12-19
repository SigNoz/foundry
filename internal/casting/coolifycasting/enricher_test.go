package coolifycasting

import (
	"context"
	"testing"

	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/api/v1alpha1/installation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnrichStatus(t *testing.T) {
	tests := []struct {
		name                   string
		installationName       string
		pass                   bool
		expectedTelemetryStore []string
		expectedKeeperClient   []string
		expectedKeeperRaft     []string
		expectedMetaStoreDSN   []string
		expectedSignozAPI      []string
		expectedSignozOpamp    []string
		expectedIngesterOTLP   []string
		expectedMCPHTTP        []string
	}{
		{
			name:                   "StandardName_Valid",
			installationName:       "signoz",
			pass:                   true,
			expectedTelemetryStore: []string{"tcp://signoz-telemetrystore-clickhouse-0-0:9000"},
			expectedKeeperClient:   []string{"tcp://signoz-telemetrykeeper-clickhousekeeper-0:9181"},
			expectedKeeperRaft:     []string{"tcp://signoz-telemetrykeeper-clickhousekeeper-0:9234"},
			expectedMetaStoreDSN:   []string{"tcp://signoz-metastore-postgres-0:5432"},
			expectedSignozAPI:      []string{"tcp://signoz-signoz-0:8080"},
			expectedSignozOpamp:    []string{"ws://signoz-signoz-0:4320"},
			expectedIngesterOTLP:   []string{"tcp://signoz-ingester:4318", "tcp://signoz-ingester:4317"},
			expectedMCPHTTP:        []string{"http://signoz-mcp:8000"},
		},
		{
			name:                   "NameContainingSignoz_Valid",
			installationName:       "demo-signoz",
			pass:                   true,
			expectedTelemetryStore: []string{"tcp://demo-signoz-telemetrystore-clickhouse-0-0:9000"},
			expectedKeeperClient:   []string{"tcp://demo-signoz-telemetrykeeper-clickhousekeeper-0:9181"},
			expectedKeeperRaft:     []string{"tcp://demo-signoz-telemetrykeeper-clickhousekeeper-0:9234"},
			expectedMetaStoreDSN:   []string{"tcp://demo-signoz-metastore-postgres-0:5432"},
			expectedSignozAPI:      []string{"tcp://demo-signoz-signoz-0:8080"},
			expectedSignozOpamp:    []string{"ws://demo-signoz-signoz-0:4320"},
			expectedIngesterOTLP:   []string{"tcp://demo-signoz-ingester:4318", "tcp://demo-signoz-ingester:4317"},
			expectedMCPHTTP:        []string{"http://demo-signoz-mcp:8000"},
		},
		{
			name:                   "NameContainingComponentTokens_Valid",
			installationName:       "my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts",
			pass:                   true,
			expectedTelemetryStore: []string{"tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-telemetrystore-clickhouse-0-0:9000"},
			expectedKeeperClient:   []string{"tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-telemetrykeeper-clickhousekeeper-0:9181"},
			expectedKeeperRaft:     []string{"tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-telemetrykeeper-clickhousekeeper-0:9234"},
			expectedMetaStoreDSN:   []string{"tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-metastore-postgres-0:5432"},
			expectedSignozAPI:      []string{"tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-signoz-0:8080"},
			expectedSignozOpamp:    []string{"ws://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-signoz-0:4320"},
			expectedIngesterOTLP:   []string{"tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-ingester:4318", "tcp://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-ingester:4317"},
			expectedMCPHTTP:        []string{"http://my-signoz-metastore-telemetrykeeper-telemetrystore-clickhouse-user-scripts-mcp:8000"},
		},
	}

	kinds := []v1alpha1.MoldingKind{
		v1alpha1.MoldingKindTelemetryStore,
		v1alpha1.MoldingKindTelemetryKeeper,
		v1alpha1.MoldingKindMetaStore,
		v1alpha1.MoldingKindSignoz,
		v1alpha1.MoldingKindIngester,
		v1alpha1.MoldingKindMCP,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := installation.Default(&installation.Casting{})
			cfg.Metadata.Name = tt.installationName
			cfg.Spec.MCP.Spec.Enabled = v1alpha1.BoolPtr(true)
			cfg.Spec.TelemetryKeeper.Spec.Config.Data = map[string]string{
				"keeper-0.yaml": "logger:\n  level: information",
			}
			cfg.Spec.TelemetryStore.Spec.Config.Data = map[string]string{
				"config-0-0.yaml": "logger:\n  level: information",
				"functions.yaml":  "functions: []",
			}
			cfg.Spec.Ingester.Spec.Config.Data = map[string]string{
				"ingester.yaml": "service: {}",
				"opamp.yaml":    "server_endpoint: ws://localhost:4320/v1/opamp",
			}

			enricher, err := newCoolifyMoldingEnricher(cfg)
			if !tt.pass {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)

			for _, kind := range kinds {
				err := enricher.EnrichStatus(context.Background(), kind, cfg)
				require.NoError(t, err)
			}

			assert.Equal(t, tt.expectedTelemetryStore, cfg.Spec.TelemetryStore.Status.Addresses.TCP)
			assert.Equal(t, tt.expectedKeeperClient, cfg.Spec.TelemetryKeeper.Status.Addresses.Client)
			assert.Equal(t, tt.expectedKeeperRaft, cfg.Spec.TelemetryKeeper.Status.Addresses.Raft)
			assert.Equal(t, tt.expectedMetaStoreDSN, cfg.Spec.MetaStore.Status.Addresses.DSN)
			assert.Equal(t, tt.expectedSignozAPI, cfg.Spec.Signoz.Status.Addresses.APIServer)
			assert.Equal(t, tt.expectedSignozOpamp, cfg.Spec.Signoz.Status.Addresses.Opamp)
			assert.Equal(t, tt.expectedIngesterOTLP, cfg.Spec.Ingester.Status.Addresses.OTLP)
			assert.Equal(t, tt.expectedMCPHTTP, cfg.Spec.MCP.Status.Addresses.HTTP)
		})
	}
}
