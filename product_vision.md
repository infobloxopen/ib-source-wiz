I’d document the plugin around this default: use **Wiz reports for inventory**, use **direct GraphQL for vulnerability findings and vulnerability definitions**, and use **registry-manifest enrichment for exact OCI image layers** keyed by the image identifiers that Wiz exposes. Public Wiz partner docs explicitly say large exports are handled through reports, list **Container**, **Container Image**, and **Kubernetes Cluster** as inventory objects, and show asset-scoped vulnerability fields such as `fixedVersion`, `remediation`, and container/image context in `vulnerabilityFindings`. Public Wiz content also shows layer-by-layer image analysis, base-layer attribution, and SBOM support, but I did not find a public Wiz GraphQL/report surface that clearly enumerates the full OCI layer manifest, so I would treat exact layer enumeration as an enrichment step rather than a pure-Wiz query. ([docs.brinqa.com][1])

## README draft for `cloudquery/wiz`

### What the plugin syncs by default

The default table set should be:

* `wiz_kubernetes_clusters`
* `wiz_containers`
* `wiz_container_images`
* `wiz_image_layers`
* `wiz_vulnerability_findings`
* `wiz_vulnerabilities`

Optional tables should be:

* `wiz_pods`
* `wiz_image_components` (from SBOM reports)
* `wiz_audit_log_entries`
* `wiz_issues`

That default gives the path you asked for: **cluster → running containers → running images → image layers → CVEs → fixes**. The joins come directly from Wiz’s published mappings: container inventory includes `imageExternalId`, `clusterExternalId`, and `clusterName`; container-image inventory includes image/repository fields and Kubernetes cluster context; vulnerability findings include asset metadata plus container-image/container-specific fields like `imageId`, `ImageExternalId`, `PodNamespace`, `PodName`, and `NodeName`. ([docs.brinqa.com][1])

### What users need to configure

CloudQuery source configs use the standard `kind: source` shape with `name`, `path`, `registry`, `version`, `tables`, `destinations`, and nested plugin `spec`. CloudQuery also uses `backend_options` for incremental state, and the common destination pattern is a PostgreSQL destination with `write_mode: overwrite-delete-stale`. ([GitHub][2])

```yaml
kind: source
spec:
  name: "wiz"
  registry: "github"          # or "cloudquery" once published there
  path: "your-org/cloudquery-source-wiz"
  version: "v0.1.0"
  destinations: ["postgresql"]
  tables:
    - "wiz_kubernetes_clusters"
    - "wiz_containers"
    - "wiz_container_images"
    - "wiz_image_layers"
    - "wiz_vulnerability_findings"
    - "wiz_vulnerabilities"
  backend_options:
    table_name: "cq_state_wiz"
    connection: "@@plugins.postgresql.connection"
  spec:
    graphql_endpoint: "${WIZ_GRAPHQL_ENDPOINT}"   # e.g. https://api.us1.app.wiz.io/graphql
    token_url: "${WIZ_TOKEN_URL}"
    audience: "${WIZ_AUDIENCE}"
    client_id: "${WIZ_CLIENT_ID}"
    client_secret: "${WIZ_CLIENT_SECRET}"

    project_ids: []             # empty = all projects granted to the service account
    page_size: 100
    max_retries: 5
    request_timeout: "10m"
    report_timeout: "4h"

    inventory:
      mode: "report"
      resource_types:
        - "KUBERNETES_CLUSTER"
        - "CONTAINER"
        - "CONTAINER_IMAGE"
      include_pods: false
      include_wiz_json: true
      include_cloud_json: false

    findings:
      mode: "auto"              # prefer vulnerabilityFindings, fall back to report mode if needed
      include_resolved: true
      overlap: "24h"

    vulnerabilities:
      enabled: true

    image_layers:
      mode: "registry"          # exact OCI layer digests/sizes come from registry manifests
      cache_by_digest: true

    sbom:
      enabled: false            # optional package/component inventory
      standard: "CycloneDX"
---
kind: destination
spec:
  name: "postgresql"
  path: "cloudquery/postgresql"
  registry: "cloudquery"
  version: "v8.x.x"
  write_mode: "overwrite-delete-stale"
  spec:
    connection_string: "${POSTGRES_DSN}"
```

The recommended defaults behind that YAML are aligned with the public Wiz guidance: use page size `100`, request timeout `600s`, report timeout `4h`, and reports for large inventory exports. The full GraphQL endpoint is typically `https://api.<region>.app.wiz.io/graphql`; token URL and audience depend on the IdP backing the Wiz service account. Public docs show Cognito using `https://auth.app.wiz.io/oauth/token` with audience `wiz-api`, and Auth0 using `https://auth.wiz.io/oauth/token` with audience `beyond-api`. ([docs.brinqa.com][1])

### Service account requirements

Document the service account as a **Custom Integration (GraphQL API)** account, scoped to the relevant Wiz projects. Public setup guides from Port and Illumio both use that service-account type and project scoping model. ([docs.port.io][3])

For the default plugin mode, I would document these Wiz scopes as the baseline:

* `read:projects`
* the tenant’s inventory/resource read scope: **`read:inventory` or `read:resources`**
* `read:vulnerabilities`
* `read:reports`
* `create:reports`

That recommendation is a merge of several public integration guides: Port documents `read:projects`, `read:issues`, `read:vulnerabilities`, and `read:inventory`; Drata documents `read:resources`, `read:vulnerabilities`, and `read:issues`; Illumio documents `read:issues`, `read:vulnerabilities`, `read:projects`, `read:reports`, and `create:reports`. Since your default plugin does not need issue tables to answer your target questions, `read:issues` can stay optional. ([docs.port.io][3])

For a broader “report automation / SBOM / compliance” mode, some public docs recommend much wider permissions, including `admin:reports`, `update:reports`, `delete:reports`, and `write:reports`, plus broad read scopes. I would not make those the default, but I would document them as an **expanded compatibility mode** because some tenants or workflows may require them for report reuse, SBOM download, or evidence workflows. ([RegScale][4])

For exact `wiz_image_layers`, document one more requirement clearly: the plugin also needs **read access to the image registry manifests** for the registries represented in Wiz. That is not a Wiz service-account permission; it is separate registry or cloud-provider auth. Public Wiz material shows layer-by-layer analysis and SBOM/report support, but not a public layer-list endpoint that would let you rely on Wiz alone for exact OCI layers. ([wiz.io][5])

## Recommended table schema

### `wiz_kubernetes_clusters`

Recommended columns:

* `id`
* `external_id`
* `name`
* `status`
* `cloud_platform`
* `cloud_provider_url`
* `subscription_id`
* `subscription_name`
* `project_ids`
* `project_names`
* `region`
* `last_seen`
* `source_created_date`
* `source_last_modified`
* `first_seen`
* `raw_json`

These come from Wiz’s common inventory attributes, which public docs show as shared across inventory objects and include `providerUniqueId` / `externalId`, `status`, `region`, project/account metadata, `lastSeen`, `createdAt`, `updatedAt`, and `firstSeen`. ([docs.brinqa.com][1])

### `wiz_containers`

Recommended columns:

* `id`
* `external_id`
* `name`
* `image_external_id`
* `host_external_id`
* `runtime`
* `cluster_external_id`
* `cluster_name`
* `kubernetes_namespace_external_id`
* `kubernetes_flavour`
* `status`
* `last_seen`
* `source_last_modified`
* `raw_json`

These fields map directly to the public container inventory mappings. ([docs.brinqa.com][1])

### `wiz_container_images`

Recommended columns:

* `id`
* `external_id`
* `name`
* `image`
* `image_tag`
* `registry`
* `repo_external_id`
* `cluster_external_id`
* `cluster_name`
* `digest`            # normalized when present in export/raw JSON or registry enrichment
* `status`
* `last_seen`
* `source_last_modified`
* `raw_json`

Public mappings show `imageTag`, `registry`, `repoExternalId`, and cluster context for container images. I would add a normalized `digest` column in the plugin even though the public mapping excerpt does not spell it out, because your joins and layer enrichment work much better when digest is present; populate it from export/raw JSON when available, otherwise from vulnerability/image IDs or registry lookup. ([docs.brinqa.com][1])

### `wiz_image_layers`

Recommended columns:

* `image_digest`
* `image_id`
* `layer_digest`
* `media_type`
* `size_bytes`
* `order_index`
* `source`            # `registry` or `wiz_json`
* `raw_json`

This table should be treated as **plugin-defined enrichment**, not as a guaranteed native Wiz GraphQL table. Public Wiz material supports the concept—Wiz scans images layer by layer, distinguishes base-layer findings, and supports SBOM workflows—but I would not model `wiz_image_layers` as a guaranteed direct Wiz GraphQL query without tenant proof. ([wiz.io][5])

### `wiz_vulnerability_findings`

Recommended columns:

* `id`
* `portal_url`
* `name`
* `cve_description`
* `cvss_severity`
* `vendor_severity`
* `score`
* `exploitability_score`
* `impact_score`
* `has_exploit`
* `has_cisa_kev_exploit`
* `status`
* `first_detected_at`
* `last_detected_at`
* `resolved_at`
* `description`
* `remediation`
* `detailed_name`
* `version`
* `fixed_version`
* `detection_method`
* `location_path`
* `resolution_reason`
* `vulnerable_asset_id`
* `vulnerable_asset_type`
* `vulnerable_asset_name`
* `image_id`
* `image_external_id`
* `pod_namespace`
* `pod_name`
* `node_name`
* `raw_json`

The public `vulnerabilityFindings` collector example includes exactly the fields you need for CVE/fix workflows, including `fixedVersion`, `remediation`, and the container/container-image-specific fields needed to relate findings back to images and pods. Brinqa’s public mappings also show `firstDetectedAt`, `lastDetectedAt`, `resolvedAt`, `remediation`, `detectionMethod`, and `locationPath` for vulnerability records. ([Cribl Docs][6])

### `wiz_vulnerabilities`

Recommended columns:

* `id`
* `external_id`
* `name`
* `description`
* `severity`
* `published_at`
* `published_date`
* `modified_date`
* `has_cisa_kev_exploit`
* `exploit_available`
* `exploit_in_the_wild`
* `affected_packages_json`
* `source_url`
* `source_feeds_json`
* `raw_json`

Public Brinqa docs show the `vulnerabilities` query returning fields such as `externalId`, `publishedAt`, `severity`, `sourceFeeds`, and `sourceUrl`. An older public client also shows `publishedDate`, `modifiedDate`, and `affectedPackages { name version fixVersion }`, which is useful for normalizing package-level fix versions. ([docs.brinqa.com][1])

### Optional tables

`wiz_pods` is worth supporting but not enabling by default. Public Cyware docs for Wiz inventory reports show `POD` as an inventory report entity type alongside `CONTAINER`, `CONTAINER_IMAGE`, and `KUBERNETES_CLUSTER`. `wiz_image_components` can come from SBOM report downloads in CycloneDX or SPDX when users want package/component-level inventory rather than just exact OCI layers. ([techdocs.cyware.com][7])

## Queries the plugin should run

### 1. Inventory report workflow

Use Wiz reports for inventory, because public docs explicitly say GraphQL is not the preferred path for large exports and show the standard report workflow of `reports`, `createReport`, `rerunReport`, and `report(id)` to obtain the download URL. ([docs.brinqa.com][1])

```graphql
query ReportsSearch($filterBy: ReportFilters, $first: Int, $after: String) {
  reports(first: $first, after: $after, filterBy: $filterBy) {
    nodes {
      id
      name
      lastRun { id runAt }
      lastSuccessfulRun { id runAt }
      type { id name }
    }
    pageInfo { hasNextPage endCursor }
  }
}

mutation CreateReport($input: CreateReportInput!) {
  createReport(input: $input) {
    report { id }
  }
}

query ReportDownloadUrl($reportId: ID!) {
  report(id: $reportId) {
    id
    name
    lastRun { id url status }
  }
}
```

Use that workflow to create inventory reports for `KUBERNETES_CLUSTER`, `CONTAINER`, `CONTAINER_IMAGE`, and optionally `POD`. If the tenant supports “include Wiz JSON,” turn it on so every row can carry a forward-compatible raw payload. Public third-party docs also show `POD`, `CONTAINER`, `CONTAINER_IMAGE`, and `KUBERNETES_CLUSTER` as valid inventory report entity types and show options to include Wiz JSON. ([techdocs.cyware.com][7])

### 2. Vulnerability findings

Use `vulnerabilityFindings` as the primary fact query when available. The public Cribl collector shows the operation name, pagination pattern, and the fields that matter for your use case, including `fixedVersion`, `remediation`, and the vulnerable asset unions for container images and containers. ([Cribl Docs][6])

```graphql
query VulnerabilityFindingsPage(
  $filterBy: VulnerabilityFindingFilters,
  $first: Int,
  $after: String,
  $orderBy: VulnerabilityFindingOrder
) {
  vulnerabilityFindings(
    filterBy: $filterBy,
    first: $first,
    after: $after,
    orderBy: $orderBy
  ) {
    nodes {
      id
      portalUrl
      name
      CVEDescription
      CVSSSeverity
      score
      exploitabilityScore
      impactScore
      hasExploit
      hasCisaKevExploit
      status
      vendorSeverity
      firstDetectedAt
      lastDetectedAt
      resolvedAt
      description
      remediation
      detailedName
      version
      fixedVersion
      detectionMethod
      locationPath
      resolutionReason
      vulnerableAsset {
        ... on VulnerableAssetBase {
          id
          type
          name
          providerUniqueId
        }
        ... on VulnerableAssetContainerImage {
          imageId
        }
        ... on VulnerableAssetContainer {
          ImageExternalId
          VmExternalId
          PodNamespace
          PodName
          NodeName
        }
      }
    }
    pageInfo { hasNextPage endCursor }
  }
}
```

The filters you should expose in plugin config are the ones that help incremental sync and targeting: `assetId`, `assetType`, `containerRegistry`, `projectId`, `hasFix`, `isBaseLayer`, `isScannedFromRegistry`, and `isScannedFromWorkload`. Those are all documented in Brinqa’s public vulnerability operation options. ([docs.brinqa.com][1])

### 3. Vulnerability definitions

Use `vulnerabilities` as the CVE/package dimension query. Public docs show the modern fields like `externalId`, `publishedAt`, `severity`, and `sourceFeeds`, while an older public client shows `modifiedDate` and `affectedPackages.fixVersion`, which is useful for package-level fix normalization. ([docs.brinqa.com][1])

```graphql
query VulnerabilityDefinitions(
  $filterBy: VulnerabilityFilters,
  $first: Int,
  $after: String
) {
  vulnerabilities(filterBy: $filterBy, first: $first, after: $after) {
    nodes {
      id
      externalId
      name
      description
      publishedAt
      severity
      hasCisaKevExploit
      sourceUrl
      sourceFeeds { id name url }
      # if your tenant exposes them, also request:
      # publishedDate
      # modifiedDate
      # affectedPackages { name version fixVersion }
    }
    pageInfo { hasNextPage endCursor }
  }
}
```

### 4. Optional audit/change feed

An optional `wiz_audit_log_entries` table is worth supporting. Public Cribl docs show `auditLogEntries(first, after, filterBy)` with `timestamp`, `action`, `status`, `sourceIP`, `serviceAccount`, and `user`. ([Cribl Docs][6])

## How the client should be set up

I would implement this as a **Go source plugin using the CloudQuery plugin SDK**. CloudQuery’s public SDK docs say the SDK is for building source and destination plugins, and that source plugins extract information from third-party APIs while the SDK handles transformations, concurrency, logging, testing, and destination-agnostic output. ([GitHub][8])

The client setup should look like this:

```go
type Spec struct {
    GraphQLEndpoint string        `json:"graphql_endpoint"`
    TokenURL        string        `json:"token_url"`
    Audience        string        `json:"audience"`
    ClientID        string        `json:"client_id"`
    ClientSecret    string        `json:"client_secret"`
    ProjectIDs      []string      `json:"project_ids"`
    PageSize        int           `json:"page_size"`
    MaxRetries      int           `json:"max_retries"`
    RequestTimeout  time.Duration `json:"request_timeout"`
    ReportTimeout   time.Duration `json:"report_timeout"`

    Inventory struct {
        Mode            string   `json:"mode"`              // report
        ResourceTypes   []string `json:"resource_types"`
        IncludePods     bool     `json:"include_pods"`
        IncludeWizJSON  bool     `json:"include_wiz_json"`
        IncludeCloudJSON bool    `json:"include_cloud_json"`
    } `json:"inventory"`

    Findings struct {
        Mode           string        `json:"mode"`          // auto | findings | report
        IncludeResolved bool         `json:"include_resolved"`
        Overlap        time.Duration `json:"overlap"`
    } `json:"findings"`

    Vulnerabilities struct {
        Enabled bool `json:"enabled"`
    } `json:"vulnerabilities"`

    ImageLayers struct {
        Mode          string `json:"mode"` // registry | auto | none
        CacheByDigest bool   `json:"cache_by_digest"`
    } `json:"image_layers"`

    SBOM struct {
        Enabled  bool   `json:"enabled"`
        Standard string `json:"standard"` // CycloneDX | SPDX
    } `json:"sbom"`
}

type Capabilities struct {
    Reports               bool
    VulnerabilityFindings bool
    Vulnerabilities       bool
    IssuesV2              bool
    Issues                bool
    AuditLogEntries       bool
    AuditLogs             bool
}
```

At startup, do OAuth client-credentials auth, build one HTTP client, and then run **capability probes**. Public examples vary across tenants and ecosystem clients: `issuesV2` vs `issues`, `auditLogEntries` vs `auditLogs`, and older `resources` / `cloudResourcesV2` patterns for inventory. I would prefer real GraphQL introspection when it is allowed, but I would also support fallback probes against expected operations because some environments restrict introspection. ([docs.brinqa.com][1])

Probe order:

1. `reports`
2. `createReport`
3. `vulnerabilityFindings`
4. `vulnerabilities`
5. `issuesV2`, then `issues`
6. `auditLogEntries`, then `auditLogs`

## How the results map back to plugin types

The mapping layer should be simple and explicit:

* **Report-backed resolvers** download a report, parse CSV (and optionally the embedded raw Wiz JSON), normalize the row into a strongly typed Go struct, then emit rows for CloudQuery.
* **GraphQL-backed resolvers** page on `first/after`, flatten unions into columns, and always keep the raw node JSON in a `raw_json` column for forward compatibility.
* **Layer enrichment resolvers** read `wiz_container_images`, determine the strongest available image key (`digest` first, then image ID, then repo+tag), fetch the registry manifest, and emit one row per layer.

For example:

```go
type Container struct {
    ID                     string
    ExternalID             string
    Name                   string
    ImageExternalID        string
    HostExternalID         string
    Runtime                string
    ClusterExternalID      string
    ClusterName            string
    NamespaceExternalID    string
    KubernetesFlavour      string
    Status                 string
    LastSeen               *time.Time
    SourceLastModified     *time.Time
    RawJSON                json.RawMessage
}

type VulnerabilityFinding struct {
    ID                  string
    Name                string
    CVEDescription      string
    Score               *float64
    VendorSeverity      string
    CVSSSeverity        string
    Status              string
    FirstDetectedAt     *time.Time
    LastDetectedAt      *time.Time
    ResolvedAt          *time.Time
    Remediation         string
    FixedVersion        string
    DetectionMethod     string
    LocationPath        string
    VulnerableAssetID   string
    VulnerableAssetType string
    VulnerableAssetName string
    ImageID             string
    ImageExternalID     string
    PodNamespace        string
    PodName             string
    NodeName            string
    RawJSON             json.RawMessage
}
```

The CloudQuery table definitions should expose the normalized join keys as first-class columns instead of forcing users to reach into JSON. The most important keys are `cluster_external_id`, `image_external_id`, `image_id`, and `image_digest`. The raw JSON still matters because report formats and tenant schemas evolve, and public docs already show schema evolution across inventory, issues, and vulnerability sync modes. ([docs.brinqa.com][1])

## Incremental sync plan

For **inventory**, I would default to **full report snapshots each sync** and rely on destination-side stale deletion. CloudQuery already supports state backends through `backend_options`, but inventory is relationship-heavy and deletions matter, so a snapshot model is simpler and more reliable than trying to incrementalize every graph edge. Public Wiz mappings still expose `updatedAt` / `SOURCE_LAST_MODIFIED`, `lastSeen`, and `firstSeen`, so those fields should be stored even if the plugin’s operational model for inventory is snapshot-based. ([CloudQuery][9])

For **vulnerability findings**, use an incremental watermark with an overlap window. In direct `vulnerabilityFindings` mode, page by the newest available tenant field and always overlap by at least a day; in report mode, prefer Wiz’s `updatedAt`-style report filtering. Public Brinqa changelog text says their vulnerability sync was changed to use regular reports with an `updatedAt` date filter as recommended by Wiz, and Cribl explicitly warns that relying only on `createdAt` misses later updates. ([docs.brinqa.com][1])

For **vulnerability definitions**, upsert by `id` and use `modifiedDate` when the tenant exposes it; otherwise use a rolling refresh window. Public older client code shows `modifiedDate`, while newer public Brinqa docs show the modern `vulnerabilities` definition query surface. ([GitHub][10])

For **image layers**, only recompute rows for new or changed image digests. Once an image digest is immutable, its OCI layer list is immutable too, so this is the cheapest table to keep current.

## SQL the plugin user would run to validate the expected state

These are the queries I would put in the docs.

List Kubernetes clusters:

```sql
select external_id, name, status, cloud_platform, region
from wiz_kubernetes_clusters
order by name;
```

Show container images running on a cluster:

```sql
select distinct
  c.cluster_name,
  ci.image,
  ci.registry,
  ci.repo_external_id,
  ci.digest
from wiz_containers c
join wiz_container_images ci
  on ci.external_id = c.image_external_id
where c.cluster_external_id = $1
order by ci.image;
```

Show pods on a cluster, if pod sync is enabled:

```sql
select pod_name, namespace, node_name, image_external_id
from wiz_pods
where cluster_external_id = $1
order by namespace, pod_name;
```

Show image layers for an image digest:

```sql
select order_index, layer_digest, media_type, size_bytes
from wiz_image_layers
where image_digest = $1
order by order_index;
```

Show CVEs and known fixes for an image:

```sql
select
  vf.name as cve,
  vf.vendor_severity,
  vf.score,
  vf.fixed_version,
  vf.remediation,
  vf.location_path
from wiz_vulnerability_findings vf
where vf.image_id = $1
   or vf.image_external_id = $2
order by vf.vendor_severity desc, vf.score desc nulls last;
```

Show package-level fixes when the vulnerability definition exposes them:

```sql
select
  v.external_id as cve,
  v.affected_packages_json
from wiz_vulnerabilities v
where v.external_id = $1;
```

## Build order

I would implement it in this order:

1. Scaffold the Go source plugin and parse the YAML `spec`.
2. Add OAuth client-credentials auth and capability probing.
3. Implement report-backed inventory tables for clusters, containers, container images, and optional pods.
4. Implement `vulnerabilityFindings` and `vulnerabilities`.
5. Implement `wiz_image_layers` as registry-manifest enrichment keyed by normalized image IDs/digests.
6. Add optional SBOM and audit-log tables.
7. Write acceptance tests around the SQL examples above.

That gets you to a plugin whose **default** behavior matches the state you described, while keeping the one fuzzy area—exact OCI layers—explicitly separated from the pure Wiz GraphQL/report surfaces.

[1]: https://docs.brinqa.com/docs/connectors/wiz/ "https://docs.brinqa.com/docs/connectors/wiz/"
[2]: https://github.com/yandex-cloud/cq-source-yc "https://github.com/yandex-cloud/cq-source-yc"
[3]: https://docs.port.io/build-your-software-catalog/sync-data-to-catalog/code-quality-security/wiz/ "https://docs.port.io/build-your-software-catalog/sync-data-to-catalog/code-quality-security/wiz/"
[4]: https://regscale.readme.io/docs/wiz "https://regscale.readme.io/docs/wiz"
[5]: https://www.wiz.io/academy/container-security/container-image-scanning "https://www.wiz.io/academy/container-security/container-image-scanning"
[6]: https://docs.cribl.io/stream/4.3/usecase-wiz-api/ "https://docs.cribl.io/stream/4.3/usecase-wiz-api/"
[7]: https://techdocs.cyware.com/co/en/wiz.html "https://techdocs.cyware.com/co/en/wiz.html"
[8]: https://github.com/cloudquery/plugin-sdk "https://github.com/cloudquery/plugin-sdk"
[9]: https://www.cloudquery.io/blog/introducing-the-new-orca-source-plugin "https://www.cloudquery.io/blog/introducing-the-new-orca-source-plugin"
[10]: https://github.com/EvotecIT/WizCloud/raw/refs/heads/master/WizCloud/GraphQlQueries.cs "https://github.com/EvotecIT/WizCloud/raw/refs/heads/master/WizCloud/GraphQlQueries.cs"

