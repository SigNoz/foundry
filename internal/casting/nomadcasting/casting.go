package nomadcasting

import (
	"context"
	"embed"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/api/v1alpha1/installation"
	"github.com/signoz/foundry/internal/casting"
	"github.com/signoz/foundry/internal/domain"
	"github.com/signoz/foundry/internal/errors"
	"github.com/signoz/foundry/internal/molding"
)

//go:embed templates/*.gotmpl
var templates embed.FS

var jobspec = domain.MustNewTemplateFromFS(templates, "templates/signoz.nomad.hcl.gotmpl", domain.FormatText)

type Casting struct{}

func (c Casting) Enricher(_ context.Context, config *installation.Casting) (molding.MoldingEnricher, error) {
	// All tasks in one allocation share the loopback network. Reject topologies
	// that would bind a second instance of the same port.
	for _, entry := range []struct {
		name     string
		spec     v1alpha1.MoldingSpec
		replicas int
	}{
		{"telemetrykeeper", config.Spec.TelemetryKeeper.Spec, 1},
		{"telemetrystore", config.Spec.TelemetryStore.Spec, 0},
		{"metastore", config.Spec.MetaStore.Spec, 1},
		{"signoz", config.Spec.Signoz.Spec, 1},
		{"ingester", config.Spec.Ingester.Spec, 1},
		{"mcp", config.Spec.MCP.Spec, 1},
	} {
		if !entry.spec.IsEnabled() {
			if entry.name != "mcp" {
				return nil, errors.Newf(errors.TypeUnsupported, "Nomad installation requires %s to be enabled", entry.name)
			}
			continue
		}
		cluster := entry.spec.Cluster
		if (cluster.Replicas != nil && *cluster.Replicas != entry.replicas) || (cluster.Shards != nil && *cluster.Shards > 1) {
			return nil, errors.Newf(errors.TypeUnsupported, "the Nomad single-allocation jobspec supports one %s instance", entry.name)
		}
	}
	return c, nil
}

func (Casting) EnrichStatus(_ context.Context, kind v1alpha1.MoldingKind, cfg *installation.Casting) error {
	switch kind {
	case v1alpha1.MoldingKindTelemetryKeeper:
		client, raft := 9181, 9234
		if cfg.Spec.TelemetryKeeper.Kind == installation.TelemetryKeeperKindZookeeper {
			client, raft = 2181, 2888
		}
		cfg.Spec.TelemetryKeeper.Status.Addresses.Client = []string{domain.MustNewAddress("tcp", "127.0.0.1", client).String()}
		cfg.Spec.TelemetryKeeper.Status.Addresses.Raft = []string{domain.MustNewAddress("tcp", "127.0.0.1", raft).String()}
	case v1alpha1.MoldingKindTelemetryStore:
		cfg.Spec.TelemetryStore.Status.Addresses.TCP = []string{"tcp://127.0.0.1:9000"}
	case v1alpha1.MoldingKindMetaStore:
		if cfg.Spec.MetaStore.Kind == installation.MetaStoreKindPostgres {
			cfg.Spec.MetaStore.Status.Addresses.DSN = []string{"tcp://127.0.0.1:5432"}
		}
	case v1alpha1.MoldingKindSignoz:
		cfg.Spec.Signoz.Status.Addresses.APIServer = []string{"tcp://127.0.0.1:8080"}
		cfg.Spec.Signoz.Status.Addresses.Opamp = []string{"ws://127.0.0.1:4320"}
	case v1alpha1.MoldingKindIngester:
		cfg.Spec.Ingester.Status.Addresses.OTLP = []string{"tcp://127.0.0.1:4318", "tcp://127.0.0.1:4317"}
	case v1alpha1.MoldingKindMCP:
		if cfg.Spec.MCP.Spec.IsEnabled() {
			cfg.Spec.MCP.Status.Addresses.HTTP = []string{"http://127.0.0.1:8000"}
		}
	}
	return nil
}

func (Casting) Forge(_ context.Context, config installation.Casting, _ string) ([]domain.Material, error) {
	material, err := jobspec.Render(config, filepath.Join(casting.DeploymentDir, "signoz.nomad.hcl"))
	if err != nil {
		return nil, err
	}
	return []domain.Material{material}, nil
}

func (Casting) Cast(ctx context.Context, _ installation.Casting, poursPath string) error {
	path := filepath.Join(poursPath, casting.DeploymentDir, "signoz.nomad.hcl")
	for _, action := range []string{"validate", "run"} {
		cmd := exec.CommandContext(ctx, "nomad", "job", action, path)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return errors.Wrapf(err, errors.TypeInternal, "nomad job %s failed", action)
		}
	}
	return nil
}
