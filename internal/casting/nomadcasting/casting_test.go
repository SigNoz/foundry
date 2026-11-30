package nomadcasting

import (
	"testing"

	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/api/v1alpha1/installation"
	"github.com/stretchr/testify/require"
)

func TestSingleAllocation(t *testing.T) {
	c := Casting{}
	cfg := installation.Default(&installation.Casting{})
	enricher, err := c.Enricher(t.Context(), cfg)
	require.NoError(t, err)
	for _, kind := range []v1alpha1.MoldingKind{v1alpha1.MoldingKindTelemetryKeeper, v1alpha1.MoldingKindTelemetryStore, v1alpha1.MoldingKindMetaStore, v1alpha1.MoldingKindSignoz, v1alpha1.MoldingKindIngester} {
		require.NoError(t, enricher.EnrichStatus(t.Context(), kind, cfg))
	}
	require.Equal(t, []string{"tcp://127.0.0.1:9000"}, cfg.Spec.TelemetryStore.Status.Addresses.TCP)
	require.Equal(t, []string{"tcp://127.0.0.1:5432"}, cfg.Spec.MetaStore.Status.Addresses.DSN)
	require.Equal(t, []string{"ws://127.0.0.1:4320"}, cfg.Spec.Signoz.Status.Addresses.Opamp)
	cfg.Spec.TelemetryStore.Spec.Cluster.Shards = v1alpha1.IntPtr(2)
	_, err = c.Enricher(t.Context(), cfg)
	require.ErrorContains(t, err, "one telemetrystore")
}
