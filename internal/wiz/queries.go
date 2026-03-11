// Package wiz contains read-only GraphQL queries for the Wiz API.
// IMPORTANT: This package MUST NEVER contain mutations.
// All operations must be query-only to ensure no state is modified in Wiz.
package wiz

// VulnerabilityFindingsQuery pages through vulnerability findings.
// Supports project filtering via filterBy.projectId and incremental sync
// via filterBy.lastDetectedAt (gte).
// This is a READ-ONLY query.
const VulnerabilityFindingsQuery = `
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
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

// VulnerabilitiesQuery pages through vulnerability definitions.
// Supports project filtering via filterBy.projectId.
// This is a READ-ONLY query.
const VulnerabilitiesQuery = `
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
      sourceFeeds {
        id
        name
        url
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

// GraphInventoryQuery pages through cloud resources (inventory) of a given type.
// Supports project scoping via the query.where clause.
// This is a READ-ONLY query.
const GraphInventoryQuery = `
query GraphSearch(
  $query: GraphEntityQueryInput,
  $first: Int,
  $after: String,
  $fetchTotalCount: Boolean!
) {
  graphSearch(
    query: $query,
    first: $first,
    after: $after
  ) {
    totalCount @include(if: $fetchTotalCount)
    nodes {
      entities {
        id
        name
        type
        properties
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`

// ContainerImageLayersQuery fetches image details including layer information
// from Wiz's container image graph data.
// This is a READ-ONLY query.
const ContainerImageLayersQuery = `
query ContainerImageDetails(
  $query: GraphEntityQueryInput,
  $first: Int,
  $after: String,
  $fetchTotalCount: Boolean!
) {
  graphSearch(
    query: $query,
    first: $first,
    after: $after
  ) {
    totalCount @include(if: $fetchTotalCount)
    nodes {
      entities {
        id
        name
        type
        properties
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
  }
}`
