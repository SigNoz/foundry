# SigNoz on Nomad

This example runs a single SigNoz installation on a Linux Nomad client with the Docker driver and bridge networking. Tasks share an allocation network and communicate over loopback. Nomad registers the UI service and exposes ports 8080 (UI), 4317 (OTLP/gRPC) and 4318 (OTLP/HTTP). Enabling the MCP server also exposes port 8000.

Provision three writable Nomad host volumes on the same client before submitting the job. For the default installation name the sources are `signoz-clickhouse`, `signoz-keeper` and `signoz-metastore`. Each needs its own persistent directory. Register each volume name on the node holding its data. If you change `metadata.name`, use that name as the prefix for all three volumes.

Run the following from this example directory against your Nomad cluster:

```sh
foundryctl forge -f casting.yaml
nomad job validate pours/deployment/signoz.nomad.hcl
foundryctl cast -f casting.yaml
```

The job uses one allocation with one ClickHouse shard and no additional replicas. The rendered jobspec includes the configured environment and component configuration. Protect it like the source casting.
