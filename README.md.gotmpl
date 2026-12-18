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

<p align="center"><b>Deploy SigNoz from one YAML file.</b></p>

<h3 align="center">
  <a href="https://signoz.io/docs/"><b>SigNoz Documentation</b></a> &bull;
  <a href="https://signoz.io/teams/"><b>SigNoz Cloud</b></a> &bull;
  <a href="https://signoz.io/slack"><b>Slack</b></a> &bull;
  <a href="https://signoz.io"><b>Website</b></a>
</h3>

<p align="center">
  <img alt="foundryctl deploying SigNoz and a collection agent" src="docs/readme-assets/foundry-demo.webp" width="900">
</p>

## Overview

`foundryctl` deploys [SigNoz](https://signoz.io) from a YAML file called a casting. It writes the platform's own files (a Compose file, Helm values, Kustomize manifests, systemd units or Terraform) and deploys them with the platform's own tools.

To change a setting Foundry does not expose, add a [patch](docs/concepts/patches.md) to the casting.

For dashboards and alerts managed from Kubernetes, see the [SigNoz Operator](https://github.com/SigNoz/signoz-operator). For a plain Helm install, see the [SigNoz Helm charts](https://github.com/SigNoz/charts).

## What you can deploy

Each document in a casting has a `kind`. `spec.deployment` picks where it runs.

### SigNoz

An `Installation` runs ClickHouse, ClickHouse Keeper (or ZooKeeper), PostgreSQL (or SQLite), SigNoz and the SigNoz OTel Collector, with the SigNoz MCP server as an option.

| Platform | Runs SigNoz with | |
|---|---|---|
| Docker | Docker Compose on a single host | [Get&nbsp;started](docs/examples/docker/compose/README.md) |
| Docker | Docker Swarm | [Get&nbsp;started](docs/examples/docker/swarm/README.md) |
| Kubernetes | Helm, with the [SigNoz chart](https://github.com/SigNoz/charts) | [Get&nbsp;started](docs/examples/kubernetes/helm/README.md) |
| Kubernetes | Kustomize | [Get&nbsp;started](docs/examples/kubernetes/kustomize/README.md) |
| Linux | systemd units, no containers | [Get&nbsp;started](docs/examples/systemd/binary/README.md) |
| AWS | Amazon ECS on EC2, with Terraform | [Get&nbsp;started](docs/examples/ecs/ec2/terraform/README.md) |
| Render | A Render Blueprint | [Get&nbsp;started](docs/examples/render/blueprint/README.md) |
| Railway | A Railway template | [Get&nbsp;started](docs/examples/railway/template/README.md) |
| Coolify | A Coolify stack | [Get&nbsp;started](docs/examples/coolify/stack/README.md) |

### Collection agents

A `CollectionAgent` runs OpenTelemetry Collectors that send host, container and cluster telemetry to SigNoz, self-hosted or [SigNoz Cloud](https://signoz.io/teams/).

| Platform | Runs the agent as | |
|---|---|---|
| Docker | A Compose or Swarm service on each host | [Compose](docs/examples/collectionagent/docker/compose/README.md), [Swarm](docs/examples/collectionagent/docker/swarm/README.md) |
| Kubernetes | A DaemonSet and a Deployment, with Helm or Kustomize, or through the OpenTelemetry Operator | [Helm](docs/examples/collectionagent/kubernetes/helm/README.md), [Kustomize](docs/examples/collectionagent/kubernetes/kustomize/README.md), [Operator](docs/examples/collectionagent/kubernetes/helm-opentelemetry-operator/README.md) |
| Amazon EKS | The same, plus sidecars on Fargate | [Helm](docs/examples/collectionagent/aws/kubernetes/helm/README.md), [Fargate](docs/examples/collectionagent/aws/kubernetes-serverless/kustomize/README.md) |
| Google GKE | The same, including Autopilot | [Helm](docs/examples/collectionagent/gcp/kubernetes/helm/README.md), [Autopilot](docs/examples/collectionagent/gcp/kubernetes-auto/helm/README.md) |
| Azure AKS | The same | [Helm](docs/examples/collectionagent/azure/kubernetes/helm/README.md), [Kustomize](docs/examples/collectionagent/azure/kubernetes/kustomize/README.md) |
| Amazon ECS | A daemon on EC2, or a sidecar on Fargate, with Terraform | [EC2](docs/examples/collectionagent/aws/ecs/terraform/README.md), [Fargate](docs/examples/collectionagent/aws/ecs-serverless/terraform/README.md) |
| Linux | A systemd unit | [Get&nbsp;started](docs/examples/collectionagent/systemd/binary/README.md) |

### Infrastructure

An `Infrastructure` provisions the network, machines and disks SigNoz runs on.

| Platform | Provisions | |
|---|---|---|
| AWS | An Amazon ECS cluster on EC2, with Terraform | [Get&nbsp;started](docs/examples/infrastructure/aws/ecs/terraform/README.md) |

## Getting Started

### Install foundryctl

```bash
curl -fsSL https://signoz.io/foundry.sh | bash
foundryctl version
```

For manual installs and Windows, see [Getting Started](docs/getting-started.md).

### Deploy SigNoz

Create `casting.yaml`:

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

Cast it:

```bash
foundryctl cast -f casting.yaml
```

`cast` writes the files to `pours/` and starts SigNoz. Open [http://localhost:8080](http://localhost:8080) and create your account.

### Send telemetry with a collection agent

On each host to observe, create `agent.yaml` with your SigNoz address:

```yaml
apiVersion: v1alpha1
kind: CollectionAgent
metadata:
  name: signoz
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

Cast it:

```bash
foundryctl cast -f agent.yaml
```

The agent collects host metrics and container logs, and receives OTLP from your apps on `localhost:4317` and `localhost:4318`. For SigNoz Cloud, see the [Docker agent guide](docs/examples/collectionagent/docker/compose/README.md).

## How it works

| Command | What it does |
|---|---|
| `foundryctl gauge` | Checks that the tools the casting needs are installed. |
| `foundryctl forge` | Writes the deployment files to `pours/`, and the casting with every default filled in to `casting.yaml.lock`. |
| `foundryctl cast` | Runs `gauge` and `forge`, then deploys the files in `pours/`. |

| Term | What it means |
|---|---|
| **Casting** | The YAML file you write. [Learn more](docs/concepts/casting.md) |
| **Moldings** | The SigNoz components Foundry configures. [Learn more](docs/concepts/moldings.md) |
| **Pours** | The files Foundry writes to `pours/`, laid out the way the platform expects. |
| **Patches** | [JSON Patch](https://datatracker.ietf.org/doc/html/rfc6902) operations that change single-document YAML, JSON and INI files in the pours on every forge. [Learn more](docs/concepts/patches.md) |

See the [CLI reference](docs/reference/cli.md) and the [casting file reference](docs/reference/casting-file.md).

## Documentation

- [Getting Started](docs/getting-started.md)
- [Concepts](docs/concepts/)
- [Examples](docs/examples/)
- [Reference](docs/reference/)
- [Usage data](docs/ledger.md)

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
