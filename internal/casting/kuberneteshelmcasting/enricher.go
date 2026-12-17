package kuberneteshelmcasting

import (
	"context"
	"fmt"

	"github.com/Masterminds/semver/v3"
	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/api/v1alpha1/installation"
	"github.com/signoz/foundry/internal/domain"
	"github.com/signoz/foundry/internal/errors"
	"github.com/signoz/foundry/internal/molding"
)

const (
	telemetryStorePort        = 9000
	telemetryKeeperClientPort = 2181
	telemetryKeeperRaftPort   = 2888
	clickhouseKeeperRaftPort  = 9444
	metaStorePort             = 5432
	signozAPIServerPort       = 8080
	signozOpampPort           = 4320
	ingesterOTLPGRPCPort      = 4317
	ingesterOTLPHTTPPort      = 4318
	mcpHTTPPort               = 8000
)

// Chart 1.0.0 fails the render past these, since the operator and the Job controller derive longer names from them.
const (
	telemetryStoreNameMaxLength         = 34
	telemetryStoreMigratorNameMaxLength = 57
)

var _ molding.MoldingEnricher = (*helmMoldingEnricher)(nil)

type helmMoldingEnricher struct {
	legacy bool
}

func newHelmMoldingEnricher(config *installation.Casting) *helmMoldingEnricher {
	legacy := false

	if version, err := domain.ParseVersion(installation.HelmChartVersion.Resolve(config.Metadata.Annotations)); err == nil {
		if floor, err := semver.NewConstraint(valuesV100Floor); err == nil {
			legacy = !version.Satisfies(floor)
		}
	}

	return &helmMoldingEnricher{legacy: legacy}
}

// EnrichStatus refuses what the chart has no values for.
func (e *helmMoldingEnricher) EnrichStatus(ctx context.Context, kind v1alpha1.MoldingKind, config *installation.Casting) error {
	deployment := config.Spec.Deployment

	switch kind {
	case v1alpha1.MoldingKindTelemetryStore:
		name := fmt.Sprintf("%s-telemetrystore-%s", config.Metadata.Name, config.Spec.TelemetryStore.Kind)

		if !e.legacy {
			if config.Spec.TelemetryStore.Spec.IsEnabled() && len(name) > telemetryStoreNameMaxLength {
				return errors.Newf(errors.TypeInvalidInput, "telemetrystore name %q is longer than %d characters: shorten metadata.name", name, telemetryStoreNameMaxLength)
			}

			migrator := config.Metadata.Name + "-telemetrystore-migrator"

			if len(migrator) > telemetryStoreMigratorNameMaxLength {
				return errors.Newf(errors.TypeInvalidInput, "telemetrystore migrator name %q is longer than %d characters: shorten metadata.name", migrator, telemetryStoreMigratorNameMaxLength)
			}
		}

		cluster := config.Spec.TelemetryStore.Spec.Cluster

		shards, replicas := 1, 1
		if cluster.Shards != nil && *cluster.Shards > 0 {
			shards = *cluster.Shards
		}

		if cluster.Replicas != nil {
			replicas = *cluster.Replicas + 1
		}

		addresses := []string{domain.MustNewAddress("tcp", name, telemetryStorePort).String()}
		for shard := 0; shard < shards; shard++ {
			for replica := 0; replica < replicas; replica++ {
				if shard == 0 && replica == 0 {
					continue
				}

				host := fmt.Sprintf("chi-%s-%s-%d-%d", name, "cluster", shard, replica)
				addresses = append(addresses, domain.MustNewAddress("tcp", host, telemetryStorePort).String())
			}
		}

		config.Spec.TelemetryStore.Status.Addresses.TCP = addresses

	case v1alpha1.MoldingKindTelemetryKeeper:
		spec := &config.Spec.TelemetryKeeper

		replicas := 1
		if spec.Spec.Cluster.Replicas != nil && *spec.Spec.Cluster.Replicas > 1 {
			replicas = *spec.Spec.Cluster.Replicas
		}

		var client, raft []string

		if spec.Kind == installation.TelemetryKeeperKindClickhouseKeeper {
			if e.legacy {
				return errors.Newf(errors.TypeUnsupported, "installation '%s/%s' does not support telemetrykeeper.kind: %s on chart version %q, which ships zookeeper only, set telemetrykeeper.kind: zookeeper or state chart version 1.0.0 or later", deployment.Mode, deployment.Flavor, spec.Kind, installation.HelmChartVersion.Resolve(config.Metadata.Annotations))
			}

			name := config.Metadata.Name + "-telemetrykeeper"

			client = append(client, domain.MustNewAddress("tcp", "keeper-"+name, telemetryKeeperClientPort).String())
			for i := 0; i < replicas; i++ {
				host := fmt.Sprintf("chk-%s-cluster-0-%d", name, i)

				if i > 0 {
					client = append(client, domain.MustNewAddress("tcp", host, telemetryKeeperClientPort).String())
				}

				raft = append(raft, domain.MustNewAddress("tcp", host, clickhouseKeeperRaftPort).String())
			}
		} else {
			base := fmt.Sprintf("%s-telemetrykeeper-zookeeper", config.Metadata.Name)

			for i := 0; i < replicas; i++ {
				client = append(client, domain.MustNewAddress("tcp", fmt.Sprintf("%s-%d", base, i), telemetryKeeperClientPort).String())
				raft = append(raft, domain.MustNewAddress("tcp", fmt.Sprintf("%s-%d", base, i), telemetryKeeperRaftPort).String())
			}
		}

		spec.Status.Addresses.Client = client
		spec.Status.Addresses.Raft = raft

	case v1alpha1.MoldingKindMetaStore:
		if !config.Spec.MetaStore.Spec.IsEnabled() || config.Spec.MetaStore.Kind != installation.MetaStoreKindPostgres {
			return nil
		}

		name := fmt.Sprintf("%s-metastore-%s", config.Metadata.Name, config.Spec.MetaStore.Kind)
		config.Spec.MetaStore.Status.Addresses.DSN = []string{fmt.Sprintf("postgres://%s:%d", name, metaStorePort)}

	case v1alpha1.MoldingKindSignoz:
		if !config.Spec.Signoz.Spec.IsEnabled() {
			return errors.Newf(errors.TypeUnsupported, "installation '%s/%s' cannot turn off signoz: the helm chart does not allow it, raise an issue at https://github.com/signoz/foundry/issues", deployment.Mode, deployment.Flavor)
		}

		// signoz.fullname is the fullnameOverride verbatim: no component suffix.
		name := config.Metadata.Name
		config.Spec.Signoz.Status.Addresses.APIServer = []string{domain.MustNewAddress("tcp", name, signozAPIServerPort).String()}
		config.Spec.Signoz.Status.Addresses.Opamp = []string{domain.MustNewAddress("ws", name, signozOpampPort).String()}

	case v1alpha1.MoldingKindIngester:
		if !config.Spec.Ingester.Spec.IsEnabled() {
			return errors.Newf(errors.TypeUnsupported, "installation '%s/%s' cannot turn off the ingester: the helm chart does not allow it, raise an issue at https://github.com/signoz/foundry/issues", deployment.Mode, deployment.Flavor)
		}

		name := config.Metadata.Name + "-ingester"
		config.Spec.Ingester.Status.Addresses.OTLP = []string{
			domain.MustNewAddress("tcp", name, ingesterOTLPHTTPPort).String(),
			domain.MustNewAddress("tcp", name, ingesterOTLPGRPCPort).String(),
		}

	case v1alpha1.MoldingKindMCP:
		if !config.Spec.MCP.Spec.IsEnabled() {
			return nil
		}

		host := config.Metadata.Name + "-mcp-server." + namespace(*config)
		config.Spec.MCP.Status.Addresses.HTTP = []string{domain.MustNewAddress("http", host, mcpHTTPPort).String()}
	}

	return nil
}
