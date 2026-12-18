<p align="center">
  <a href="https://signoz.io" target="_blank">
    <img alt="Foundry" src="https://github.com/user-attachments/assets/ef9a33f7-12d7-4c94-8908-0a02b22f0c18" width="100" height="100">
  </a>
</p>

<h1 align="center" style="border-bottom: none">Foundry</h1>

<p align="center">
  <a href="https://github.com/SigNoz/foundry/releases"><img alt="GitHub Release" src="https://img.shields.io/github/v/release/SigNoz/foundry?include_prereleases"></a>
  <a href="https://golang.org"><img alt="Go Version" src="https://img.shields.io/badge/Go-1.25+-blue.svg"></a>
  <a href="LICENSE"><img alt="License: AGPL v3" src="https://img.shields.io/badge/License-AGPL%20v3-blue.svg"></a>
  <a href="https://github.com/SigNoz/foundry/issues"><img alt="GitHub issues" src="https://img.shields.io/github/issues/SigNoz/foundry"></a>
  <a href="https://signoz.io/slack"><img alt="Slack" src="https://img.shields.io/badge/Slack-SigNoz-4A154B?logo=slack"></a>
</p>

<p align="center"><b>Deploy SigNoz from one YAML file.</b></p>

<p align="center">Foundry turns a single casting file into the deployment files for Docker, Kubernetes, systemd and AWS ECS, and deploys them.</p>

<h3 align="center">
  <a href="https://signoz.io/docs/"><b>SigNoz Documentation</b></a> &bull;
  <a href="https://signoz.io/teams/"><b>SigNoz Cloud</b></a> &bull;
  <a href="https://signoz.io/slack"><b>Slack</b></a> &bull;
  <a href="https://signoz.io"><b>Website</b></a>
</h3>

## Overview

Foundry is a command-line tool, `foundryctl`, that deploys [SigNoz](https://signoz.io) from a YAML file called a casting. The casting names the platform and the components you want. Foundry writes the files that platform runs on, such as a Compose file, Helm values, Kustomize manifests, systemd units or Terraform, and deploys them with the platform's own tools. For Render, Railway and Coolify, it writes the files and prints how to deploy them.

Foundry carries the wiring between the SigNoz components and the settings they need, so the files it writes work together without hand edits. Anything Foundry does not model can still be changed with patches in the same casting.

Foundry deploys SigNoz and its collection agents. To manage dashboards, alert rules and other objects inside a running SigNoz from Kubernetes, use the [SigNoz Operator](https://github.com/SigNoz/signoz-operator); to install SigNoz on Kubernetes with Helm alone, use the [SigNoz Helm charts](https://github.com/SigNoz/charts).

<p align="center">
  <img
    src="docs/assets/cli.gif"
    alt="Foundry CLI demo"
    width="900"
    loading="lazy"
    style="border-radius: 8px; border: 1px solid #30363d;"
  />
</p>

## Features

- **One file per deployment**: a casting describes the whole stack, and Foundry writes the platform's own files from it: a Compose file, Helm values, Kustomize manifests, systemd units or Terraform. Read them, commit them, or hand them to your own pipeline.
- **Many platforms**: Docker Compose and Swarm, Kubernetes with Helm or Kustomize, systemd on bare metal, AWS ECS, Render, Railway and Coolify.
- **Collection agents**: a `CollectionAgent` casting configures OpenTelemetry Collectors that send telemetry from hosts, containers and clusters to SigNoz, self-hosted or [SigNoz Cloud](https://signoz.io/teams/).
- **Infrastructure**: an `Infrastructure` casting provisions the network, machines and disks SigNoz runs on.
- **Patches**: change any generated file with [JSON Patch](https://datatracker.ietf.org/doc/html/rfc6902) operations in the casting. Foundry applies them on every forge, so your changes survive regeneration.
- **Tool checks**: before deploying, Foundry checks that the tools the deployment needs, such as Docker, Helm, kubectl or Terraform, are installed, and names any that are missing.

## Getting Started

### Install foundryctl

```bash
curl -fsSL https://signoz.io/foundry.sh | bash
```

The script downloads the release for your OS and architecture, verifies its checksum and installs `foundryctl`. [Getting Started](docs/getting-started.md) covers manual installs, Windows, and adding the binary to your `PATH`.

Verify the install:

```bash
foundryctl version
```

### Write a casting

Create a file called `casting.yaml`:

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

This casting deploys SigNoz with Docker Compose and the default settings. To deploy somewhere else, start from the casting of that platform in the [examples](docs/examples/).

### Deploy

```bash
foundryctl cast -f casting.yaml
```

`cast` checks the tools, writes the deployment files to `pours/` and deploys them. To write the files without deploying, run `foundryctl forge -f casting.yaml` instead.

The example for your platform in [`docs/examples/`](docs/examples/) shows what it deploys and how to verify it.

## Castings

A casting file holds one or more documents. The `kind` of each document says what it deploys:

| Kind | What it deploys | Examples |
|---|---|---|
| `Installation` | SigNoz: ClickHouse, ClickHouse Keeper or ZooKeeper, PostgreSQL or SQLite, SigNoz and the SigNoz OTel Collector, with the SigNoz MCP server as an option. | [Platforms](#platforms) |
| `CollectionAgent` | OpenTelemetry Collectors that send telemetry to SigNoz, on Docker, Kubernetes (including EKS, GKE and AKS), AWS ECS and systemd. | [`docs/examples/collectionagent`](docs/examples/collectionagent/) |
| `Infrastructure` | The network, machines and disks SigNoz runs on. | [`docs/examples/infrastructure`](docs/examples/infrastructure/) |

### Platforms

The `platform`, `mode` and `flavor` fields under `spec.deployment` pick where an `Installation` runs:

| Platform | Mode | Flavor | Example |
| --- | --- | --- | --- |
| - | docker | compose | [docker/compose](docs/examples/docker/compose/) |
| - | docker | swarm | [docker/swarm](docs/examples/docker/swarm/) |
| - | kubernetes | helm | [kubernetes/helm](docs/examples/kubernetes/helm/) |
| - | kubernetes | kustomize | [kubernetes/kustomize](docs/examples/kubernetes/kustomize/) |
| - | systemd | binary | [systemd/binary](docs/examples/systemd/binary/) |
| ecs | ec2 | terraform | [ecs/ec2/terraform](docs/examples/ecs/ec2/terraform/) |
| coolify | - | stack | [coolify/stack](docs/examples/coolify/stack/) |
| railway | - | template | [railway/template](docs/examples/railway/template/) |
| render | - | blueprint | [render/blueprint](docs/examples/render/blueprint/) |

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
| **Patches** | JSON Patch operations in the casting that change the pours after they are generated. [Learn more](docs/concepts/patches.md) |

The [CLI reference](docs/reference/cli.md) lists every command and flag, and the [casting file reference](docs/reference/casting-file.md) every field.

## Documentation

- [Getting Started](docs/getting-started.md) - install `foundryctl` and deploy your first SigNoz
- [Concepts](docs/concepts/) - castings, moldings, patches, annotations, infrastructure and the MCP server
- [Examples](docs/examples/) - a casting and its generated files for every supported platform
- [Reference](docs/reference/) - the CLI and the casting file
- [Usage data](docs/ledger.md) - what `foundryctl` reports and how to turn it off
- [SigNoz documentation](https://signoz.io/docs/) - everything about SigNoz itself

## Development

Build and test from the repository root:

```bash
go build ./cmd/foundryctl
go test ./...
```

The examples, the JSON schemas and this README are generated, and CI fails when the committed copies drift. Regenerate them with:

```bash
make docs
```

This README is rendered from `README.md.gotmpl`; edit the template, then run `make docs`.

## Contributing

We ❤️ contributions big or small. Open an [issue](https://github.com/SigNoz/foundry/issues) or a pull request to get started. Not sure where to begin? Just ping us on `#contributing` in our [Slack community](https://signoz.io/slack).

## Community

Come say Hi to us on [Slack](https://signoz.io/slack) 👋 to talk observability, OpenTelemetry, and SigNoz, and to connect with other users and contributors. If you have ideas, questions, or feedback, share them on [GitHub Discussions](https://github.com/SigNoz/signoz/discussions).

## License

Licensed under the [GNU Affero General Public License v3.0](LICENSE).
