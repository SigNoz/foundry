<p align="center">
  <a href="https://signoz.io" target="_blank">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/readme-assets/signoz-hero-dark.png" width="900">
      <source media="(prefers-color-scheme: light)" srcset="docs/readme-assets/signoz-hero-light.png" width="900">
      <img alt="SigNoz" src="docs/readme-assets/signoz-hero-light.png" width="900">
    </picture>
  </a>
</p>

<h1 align="center" style="border-bottom: none">Foundry</h1>

<p align="center">
  <a href="https://github.com/SigNoz/foundry/actions/workflows/ci.yaml"><img alt="CI" src="https://github.com/SigNoz/foundry/actions/workflows/ci.yaml/badge.svg"></a>
  <a href="https://github.com/SigNoz/foundry/releases"><img alt="GitHub Release" src="https://img.shields.io/github/v/release/SigNoz/foundry?include_prereleases&color=F25733"></a>
  <a href="LICENSE"><img alt="License: AGPL v3" src="https://img.shields.io/badge/License-AGPL%20v3-blue.svg"></a>
  <a href="https://github.com/SigNoz/foundry/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/SigNoz/foundry?style=flat"></a>
  <a href="https://github.com/SigNoz/foundry/issues"><img alt="GitHub issues" src="https://img.shields.io/github/issues/SigNoz/foundry"></a>
  <a href="https://signoz.io/slack"><img alt="Slack" src="https://img.shields.io/badge/Slack-SigNoz-4A154B?logo=slack"></a>
</p>

<p align="center"><b>Install SigNoz, collect telemetry for it and provision the infrastructure it runs on.</b></p>

<h3 align="center">
  <a href="https://signoz.io/docs/"><b>SigNoz Documentation</b></a> &bull;
  <a href="https://signoz.io/teams/"><b>SigNoz Cloud</b></a> &bull;
  <a href="https://signoz.io/slack"><b>Slack</b></a> &bull;
  <a href="https://signoz.io"><b>Website</b></a>
</h3>

<p align="center">
  <img alt="foundryctl casting an Installation and a CollectionAgent" src="docs/readme-assets/foundry-demo.webp" width="900">
</p>

## Overview

`foundryctl` deploys what each document in a YAML file called a casting describes: an `Installation` installs [SigNoz](https://signoz.io), a `CollectionAgent` collects telemetry for SigNoz, and an `Infrastructure` provisions the infrastructure SigNoz runs on. Foundry writes the platform's own files (a Compose file, Helm values, Kustomize manifests, systemd units or Terraform) and deploys them with the platform's own tools.

## Kinds

Each document in a casting has a `kind`. Its `spec.deployment` sets where the document is deployed, with the `platform`, `mode` and `flavor` fields. In the tables below, `-` means the field is left out.

### Installation

An `Installation` deploys SigNoz and the components under its `spec`: `telemetrystore` (ClickHouse), `telemetrykeeper` (ClickHouse Keeper or ZooKeeper), `metastore` (PostgreSQL or SQLite), `signoz`, `ingester` (SigNoz OTel Collector) and, optionally, `mcp` (SigNoz MCP server).

| Platform | Mode | Flavor | Example |
|---|---|---|---|
| - | `docker` | `compose` | [docker/compose](docs/examples/docker/compose/README.md) |
| - | `docker` | `swarm` | [docker/swarm](docs/examples/docker/swarm/README.md) |
| - | `kubernetes` | `helm` | [kubernetes/helm](docs/examples/kubernetes/helm/README.md) |
| - | `kubernetes` | `kustomize` | [kubernetes/kustomize](docs/examples/kubernetes/kustomize/README.md) |
| - | `systemd` | `binary` | [systemd/binary](docs/examples/systemd/binary/README.md) |
| `ecs` | `ec2` | `terraform` | [ecs/ec2/terraform](docs/examples/ecs/ec2/terraform/README.md) |
| `coolify` | - | `stack` | [coolify/stack](docs/examples/coolify/stack/README.md) |
| `railway` | - | `template` | [railway/template](docs/examples/railway/template/README.md) |
| `render` | - | `blueprint` | [render/blueprint](docs/examples/render/blueprint/README.md) |

### CollectionAgent

A `CollectionAgent` deploys OpenTelemetry Collectors that collect host, container and cluster telemetry for SigNoz, self-hosted or [SigNoz Cloud](https://signoz.io/teams/).

| Platform | Mode | Flavor | Example |
|---|---|---|---|
| - | `docker` | `compose` | [collectionagent/docker/compose](docs/examples/collectionagent/docker/compose/README.md) |
| - | `docker` | `swarm` | [collectionagent/docker/swarm](docs/examples/collectionagent/docker/swarm/README.md) |
| - | `kubernetes` | `helm` | [collectionagent/kubernetes/helm](docs/examples/collectionagent/kubernetes/helm/README.md), [collectionagent/kubernetes/helm-opentelemetry-operator](docs/examples/collectionagent/kubernetes/helm-opentelemetry-operator/README.md) |
| - | `kubernetes` | `kustomize` | [collectionagent/kubernetes/kustomize](docs/examples/collectionagent/kubernetes/kustomize/README.md), [collectionagent/kubernetes/kustomize-opentelemetry-operator](docs/examples/collectionagent/kubernetes/kustomize-opentelemetry-operator/README.md) |
| - | `systemd` | `binary` | [collectionagent/systemd/binary](docs/examples/collectionagent/systemd/binary/README.md) |
| `aws` | `kubernetes` | `helm` | [collectionagent/aws/kubernetes/helm](docs/examples/collectionagent/aws/kubernetes/helm/README.md) |
| `aws` | `kubernetes` | `kustomize` | [collectionagent/aws/kubernetes/kustomize](docs/examples/collectionagent/aws/kubernetes/kustomize/README.md) |
| `aws` | `kubernetes-serverless` | `kustomize` | [collectionagent/aws/kubernetes-serverless/kustomize](docs/examples/collectionagent/aws/kubernetes-serverless/kustomize/README.md) |
| `aws` | `ecs` | `terraform` | [collectionagent/aws/ecs/terraform](docs/examples/collectionagent/aws/ecs/terraform/README.md) |
| `aws` | `ecs-serverless` | `terraform` | [collectionagent/aws/ecs-serverless/terraform](docs/examples/collectionagent/aws/ecs-serverless/terraform/README.md) |
| `gcp` | `kubernetes` | `helm` | [collectionagent/gcp/kubernetes/helm](docs/examples/collectionagent/gcp/kubernetes/helm/README.md) |
| `gcp` | `kubernetes` | `kustomize` | [collectionagent/gcp/kubernetes/kustomize](docs/examples/collectionagent/gcp/kubernetes/kustomize/README.md) |
| `gcp` | `kubernetes-auto` | `helm` | [collectionagent/gcp/kubernetes-auto/helm](docs/examples/collectionagent/gcp/kubernetes-auto/helm/README.md) |
| `gcp` | `kubernetes-auto` | `kustomize` | [collectionagent/gcp/kubernetes-auto/kustomize](docs/examples/collectionagent/gcp/kubernetes-auto/kustomize/README.md) |
| `azure` | `kubernetes` | `helm` | [collectionagent/azure/kubernetes/helm](docs/examples/collectionagent/azure/kubernetes/helm/README.md) |
| `azure` | `kubernetes` | `kustomize` | [collectionagent/azure/kubernetes/kustomize](docs/examples/collectionagent/azure/kubernetes/kustomize/README.md) |

### Infrastructure

An `Infrastructure` provisions the network, machines and disks SigNoz runs on.

| Platform | Mode | Flavor | Example |
|---|---|---|---|
| `aws` | `ecs` | `terraform` | [infrastructure/aws/ecs/terraform](docs/examples/infrastructure/aws/ecs/terraform/README.md) |

## Getting Started

### Install foundryctl

```bash
curl -fsSL https://signoz.io/foundry.sh | bash
foundryctl version
```

For manual installs and Windows, see [Getting Started](docs/getting-started.md).

### Install SigNoz

In a new directory, create `casting.yaml`:

```yaml
apiVersion: v1alpha1
kind: Installation
metadata:
  name: signoz
spec:
  deployment:
    mode: docker
    flavor: compose
```

Run `foundryctl cast` in the same directory. It reads `casting.yaml` by default:

```bash
foundryctl cast
```

`cast` writes the deployment files to `pours/` and starts SigNoz. Open [http://localhost:8080](http://localhost:8080) and create your account.

### Collect telemetry

On each host you want to observe, in a new directory, create `casting.yaml`. Replace `<signoz-host>` with the address of the host running SigNoz:

```yaml
apiVersion: v1alpha1
kind: CollectionAgent
metadata:
  name: signoz-collectionagent
spec:
  deployment:
    mode: docker
    flavor: compose
  collector:
    kind: agent
    spec:
      env:
        SIGNOZ_INGESTION_ENDPOINT: http://<signoz-host>:4318
```

Run `foundryctl cast` in the same directory:

```bash
foundryctl cast
```

The collector collects the host's metrics and its containers' logs. It also receives OTLP from applications on the same host, on `localhost:4317` (gRPC) and `localhost:4318` (HTTP). To send to SigNoz Cloud instead, see [collectionagent/docker/compose](docs/examples/collectionagent/docker/compose/README.md).

## How it works

| Command | What it does |
|---|---|
| `foundryctl gauge` | Checks that each tool the casting needs, such as Docker, Helm or Terraform, is installed and runs. |
| `foundryctl forge` | Writes the deployment files to `pours/`, and the casting with every default filled in to `casting.yaml.lock`. |
| `foundryctl cast` | Runs `gauge` and `forge`, then deploys the files in `pours/`. |

| Term | What it means |
|---|---|
| **Casting** | The YAML file you write. It holds one or more documents, each with a `kind`. [Learn more](docs/concepts/casting.md) |
| **Moldings** | The components Foundry configures from a document's `spec`, such as `telemetrystore`, `ingester` and `collector`. [Learn more](docs/concepts/moldings.md) |
| **Pours** | The files Foundry writes to `pours/`, laid out the way the platform expects. |
| **Patches** | [JSON Patch](https://datatracker.ietf.org/doc/html/rfc6902) operations that change single-document YAML, JSON and INI files in the pours on every forge. [Learn more](docs/concepts/patches.md) |

See the [CLI reference](docs/reference/cli.md) and the [casting file reference](docs/reference/casting-file.md).

## Documentation

- [Getting Started](docs/getting-started.md)
- [Concepts](docs/concepts/)
- [Examples](docs/examples/)
- [Reference](docs/reference/)

## Development

```bash
go build ./cmd/foundryctl
go test ./...
```

The examples, the JSON schemas and this README are generated. Edit `README.md.gotmpl` rather than `README.md`, then run:

```bash
make docs
```

CI fails when the committed files differ from the generated ones.

## Contributing

We ❤️ contributions big or small. Open an [issue](https://github.com/SigNoz/foundry/issues) or a pull request to get started. Not sure where to begin? Just ping us on `#contributing` in our [Slack community](https://signoz.io/slack).

## Community

Come say Hi to us on [Slack](https://signoz.io/slack) 👋 to talk observability, OpenTelemetry, and SigNoz, and to connect with other users and contributors. If you have ideas, questions, or feedback, share them on [GitHub Discussions](https://github.com/SigNoz/signoz/discussions).

## License

Licensed under the [GNU Affero General Public License v3.0](LICENSE).
