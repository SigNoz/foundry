package rendercasting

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
		expectedStoreNames     string
		expectedKeeperClient   []string
		expectedKeeperRaft     []string
		expectedKeeperNames    string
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
			expectedStoreNames:     "signoz-telemetrystore-clickhouse-0-0",
			expectedKeeperClient:   []string{"tcp://signoz-telemetrykeeper-clickhousekeeper-0:9181"},
			expectedKeeperRaft:     []string{"tcp://signoz-telemetrykeeper-clickhousekeeper-0:9234"},
			expectedKeeperNames:    "signoz-telemetrykeeper-clickhousekeeper-0",
			expectedSignozAPI:      []string{"tcp://signoz-signoz-0:8080"},
			expectedSignozOpamp:    []string{"ws://signoz-signoz-0:4320"},
			expectedIngesterOTLP:   []string{"tcp://signoz-ingester-0:4318"},
			expectedMCPHTTP:        []string{"http://signoz-mcp-0:8000"},
		},
		{
			name:                   "NameContainingSignoz_Valid",
			installationName:       "demo-signoz",
			pass:                   true,
			expectedTelemetryStore: []string{"tcp://demo-signoz-telemetrystore-clickhouse-0-0:9000"},
			expectedStoreNames:     "demo-signoz-telemetrystore-clickhouse-0-0",
			expectedKeeperClient:   []string{"tcp://demo-signoz-telemetrykeeper-clickhousekeeper-0:9181"},
			expectedKeeperRaft:     []string{"tcp://demo-signoz-telemetrykeeper-clickhousekeeper-0:9234"},
			expectedKeeperNames:    "demo-signoz-telemetrykeeper-clickhousekeeper-0",
			expectedSignozAPI:      []string{"tcp://demo-signoz-signoz-0:8080"},
			expectedSignozOpamp:    []string{"ws://demo-signoz-signoz-0:4320"},
			expectedIngesterOTLP:   []string{"tcp://demo-signoz-ingester-0:4318"},
			expectedMCPHTTP:        []string{"http://demo-signoz-mcp-0:8000"},
		},
		{
			name:                   "NameContainingComponentTokens_Valid",
			installationName:       "my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator",
			pass:                   true,
			expectedTelemetryStore: []string{"tcp://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-telemetrystore-clickhouse-0-0:9000"},
			expectedStoreNames:     "my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-telemetrystore-clickhouse-0-0",
			expectedKeeperClient:   []string{"tcp://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-telemetrykeeper-clickhousekeeper-0:9181"},
			expectedKeeperRaft:     []string{"tcp://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-telemetrykeeper-clickhousekeeper-0:9234"},
			expectedKeeperNames:    "my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-telemetrykeeper-clickhousekeeper-0",
			expectedSignozAPI:      []string{"tcp://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-signoz-0:8080"},
			expectedSignozOpamp:    []string{"ws://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-signoz-0:4320"},
			expectedIngesterOTLP:   []string{"tcp://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-ingester-0:4318"},
			expectedMCPHTTP:        []string{"http://my-signoz-ingester-mcp-telemetrykeeper-telemetrystore-migrator-mcp-0:8000"},
		},
	}

	kinds := []v1alpha1.MoldingKind{
		v1alpha1.MoldingKindTelemetryStore,
		v1alpha1.MoldingKindTelemetryKeeper,
		v1alpha1.MoldingKindSignoz,
		v1alpha1.MoldingKindIngester,
		v1alpha1.MoldingKindMCP,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := installation.Default(&installation.Casting{})
			cfg.Metadata.Name = tt.installationName
			cfg.Spec.MCP.Spec.Enabled = v1alpha1.BoolPtr(true)

			enricher, err := newRenderMoldingEnricher(cfg)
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
			assert.Equal(t, tt.expectedStoreNames, cfg.Spec.TelemetryStore.Status.Extras["service_names"])
			assert.Equal(t, tt.expectedKeeperClient, cfg.Spec.TelemetryKeeper.Status.Addresses.Client)
			assert.Equal(t, tt.expectedKeeperRaft, cfg.Spec.TelemetryKeeper.Status.Addresses.Raft)
			assert.Equal(t, tt.expectedKeeperNames, cfg.Spec.TelemetryKeeper.Status.Extras["service_names"])
			assert.Equal(t, tt.expectedSignozAPI, cfg.Spec.Signoz.Status.Addresses.APIServer)
			assert.Equal(t, tt.expectedSignozOpamp, cfg.Spec.Signoz.Status.Addresses.Opamp)
			assert.Equal(t, tt.expectedIngesterOTLP, cfg.Spec.Ingester.Status.Addresses.OTLP)
			assert.Equal(t, tt.expectedMCPHTTP, cfg.Spec.MCP.Status.Addresses.HTTP)
		})
	}
}
