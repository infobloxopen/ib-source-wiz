# ibcq-source-wiz

CloudQuery source plugin for [Wiz](https://wiz.io). Syncs Wiz inventory, vulnerability findings, and vulnerability definitions into any CloudQuery destination.

## Tables

| Table | Description |
|-------|-------------|
| `wiz_vulnerability_findings` | Vulnerability findings with CVE, severity, fix, and asset context |
| `wiz_vulnerabilities` | Vulnerability definitions (CVE entries) |
| `wiz_kubernetes_clusters` | Kubernetes cluster inventory |
| `wiz_container_images` | Container image inventory |
| `wiz_containers` | Container inventory |

## Quick Start

```yaml
kind: source
spec:
  name: "wiz"
  registry: "docker"
  path: "ghcr.io/infobloxopen/ibcq-source-wiz:latest"
  destinations: ["postgresql"]
  tables: ["*"]
  spec:
    # Option 1: Client credentials (production)
    graphql_endpoint: "https://api.us1.app.wiz.io/graphql"
    token_url: "https://auth.app.wiz.io/oauth/token"
    audience: "wiz-api"
    client_id: "${WIZ_CLIENT_ID}"
    client_secret: "${WIZ_CLIENT_SECRET}"

    # Option 2: wizcli auth file (local development)
    # auth_file: "~/.wiz/auth.json"
```

## Docker

```bash
docker pull ghcr.io/infobloxopen/ibcq-source-wiz:latest
docker run -p 7777:7777 ghcr.io/infobloxopen/ibcq-source-wiz:latest
```

## Build

```bash
make build        # build binary
make test         # run tests
make docker-build # build Docker image locally
```

## Safety

- All Wiz API interactions are **read-only** (queries only, no mutations)
- Pre-commit hooks detect tokens and secrets
- Credentials are never stored in the repository
