package dockercomposecasting

import (
	"context"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/signoz/foundry/api/v1alpha1"
	"github.com/signoz/foundry/api/v1alpha1/installation"
	rootcasting "github.com/signoz/foundry/internal/casting"
	"github.com/signoz/foundry/internal/domain"
	"github.com/signoz/foundry/internal/errors"
	"github.com/signoz/foundry/internal/molding"
)

var _ molding.MoldingEnricher = (*dockerComposeMoldingEnricher)(nil)

type dockerComposeMoldingEnricher struct {
	logger   *slog.Logger
	material domain.StructuredMaterial
}

func newDockerComposeMoldingEnricher(logger *slog.Logger, config *installation.Casting) (*dockerComposeMoldingEnricher, error) {
	material, err := getComposeMaterial(config, filepath.Join(rootcasting.DeploymentDir, "compose.yaml"))
	if err != nil {
		return nil, errors.Wrapf(err, errors.TypeInternal, "failed to get compose yaml material")
	}

	return &dockerComposeMoldingEnricher{logger: logger, material: material}, nil
}

func (enricher *dockerComposeMoldingEnricher) EnrichStatus(ctx context.Context, kind v1alpha1.MoldingKind, config *installation.Casting) error {
	switch kind {
	case v1alpha1.MoldingKindTelemetryStore:
		// Get telemetrystore container names
		containerNames, err := enricher.material.GetStringSlice("services|@keys")
		if err != nil {
			return errors.Wrapf(err, errors.TypeInternal, "failed to get telemetrystore container names")
		}

		prefix := config.Metadata.Name + "-telemetrystore-clickhouse-"

		var telemetrystoreContainerNames []string
		for _, containerName := range containerNames {
			if strings.HasPrefix(containerName, prefix) && !strings.HasSuffix(containerName, "-user-scripts") {
				telemetrystoreContainerNames = append(telemetrystoreContainerNames, domain.MustNewAddress("tcp", containerName, 9000).String())
			}
		}

		config.Spec.TelemetryStore.Status.Addresses.TCP = telemetrystoreContainerNames

	case v1alpha1.MoldingKindSignoz:
		// Get signoz container names
		containerNames, err := enricher.material.GetStringSlice("services|@keys")
		if err != nil {
			return errors.Wrapf(err, errors.TypeInternal, "failed to get signoz container names")
		}

		prefix := config.Metadata.Name + "-signoz-"

		var apiServerAddr []string
		var opampAddr []string
		for _, containerName := range containerNames {
			if strings.HasPrefix(containerName, prefix) {
				apiServerAddr = append(apiServerAddr, domain.MustNewAddress("tcp", containerName, 8080).String())
				opampAddr = append(opampAddr, domain.MustNewAddress("ws", containerName, 4320).String())
			}
		}
		config.Spec.Signoz.Status.Addresses.APIServer = apiServerAddr
		config.Spec.Signoz.Status.Addresses.Opamp = opampAddr

	case v1alpha1.MoldingKindTelemetryKeeper:
		// Get telemetrykeeper container names (using service keys since they match container_name)
		containerNames, err := enricher.material.GetStringSlice("services|@keys")
		if err != nil {
			return errors.Wrapf(err, errors.TypeInternal, "failed to get telemetrykeeper container names")
		}

		clientPort, raftPort := 9181, 9234
		if config.Spec.TelemetryKeeper.Kind == installation.TelemetryKeeperKindZookeeper {
			clientPort, raftPort = 2181, 2888
		}

		prefix := config.Metadata.Name + "-telemetrykeeper-"

		var telemetrykeeperContainerNames []string
		for _, containerName := range containerNames {
			if strings.HasPrefix(containerName, prefix) {
				telemetrykeeperContainerNames = append(telemetrykeeperContainerNames, domain.MustNewAddress("tcp", containerName, clientPort).String())
			}
		}

		config.Spec.TelemetryKeeper.Status.Addresses.Client = telemetrykeeperContainerNames

		var telemetryRaftaddress []string
		for _, containerName := range containerNames {
			if strings.HasPrefix(containerName, prefix) {
				telemetryRaftaddress = append(telemetryRaftaddress, domain.MustNewAddress("tcp", containerName, raftPort).String())
			}
		}

		config.Spec.TelemetryKeeper.Status.Addresses.Raft = telemetryRaftaddress

	case v1alpha1.MoldingKindMetaStore:
		// Skip molding enrichment if sqlite
		if config.Spec.MetaStore.Kind == installation.MetaStoreKindSQLite {
			return nil
		}
		// Get metastore container names
		containerNames, err := enricher.material.GetStringSlice("services|@keys")
		if err != nil {
			return errors.Wrapf(err, errors.TypeInternal, "failed to get metastore container names")
		}

		prefix := config.Metadata.Name + "-metastore-"

		var metastoreContainerNames []string
		for _, containerName := range containerNames {
			if strings.HasPrefix(containerName, prefix) {
				metastoreContainerNames = append(metastoreContainerNames, domain.MustNewAddress("tcp", containerName, 5432).String())
			}
		}

		config.Spec.MetaStore.Status.Addresses.DSN = metastoreContainerNames

	case v1alpha1.MoldingKindIngester:
		// Compose cannot publish a host port for a scaled service, so beyond one
		// replica the endpoints are reachable only on the compose network.
		if r := config.Spec.Ingester.Spec.Cluster.Replicas; r != nil && *r > 1 {
			enricher.logger.WarnContext(ctx, "ingester host ports (4317/4318) are not published beyond one replica, the OTLP endpoints are reachable only on the compose network, run a proxy to expose them on the host")
		}

		config.Spec.Ingester.Status.Addresses.OTLP = []string{
			domain.MustNewAddress("tcp", config.Metadata.Name+"-ingester", 4318).String(),
			domain.MustNewAddress("tcp", config.Metadata.Name+"-ingester", 4317).String(),
		}
	case v1alpha1.MoldingKindMCP:
		if !config.Spec.MCP.Spec.IsEnabled() {
			return nil
		}

		// Compose cannot publish a host port for a scaled service, so beyond one
		// replica the endpoint is reachable only on the compose network.
		if r := config.Spec.MCP.Spec.Cluster.Replicas; r != nil && *r > 1 {
			enricher.logger.WarnContext(ctx, "mcp host port (8000) is not published beyond one replica, the mcp endpoint is reachable only on the compose network, run a proxy to expose it on the host")
		}

		config.Spec.MCP.Status.Addresses.HTTP = []string{
			domain.MustNewAddress("http", config.Metadata.Name+"-mcp", 8000).String(),
		}
	}

	return nil
}
