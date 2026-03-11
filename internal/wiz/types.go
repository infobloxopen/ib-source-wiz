package wiz

import (
	"encoding/json"
	"time"
)

// PageInfo represents GraphQL pagination info
type PageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

// VulnerabilityFinding represents a single vulnerability finding from Wiz
type VulnerabilityFinding struct {
	ID                  string          `json:"id"`
	PortalURL           string          `json:"portalUrl"`
	Name                string          `json:"name"`
	CVEDescription      string          `json:"CVEDescription"`
	CVSSSeverity        string          `json:"CVSSSeverity"`
	Score               *float64        `json:"score"`
	ExploitabilityScore *float64        `json:"exploitabilityScore"`
	ImpactScore         *float64        `json:"impactScore"`
	HasExploit          bool            `json:"hasExploit"`
	HasCisaKevExploit   bool            `json:"hasCisaKevExploit"`
	Status              string          `json:"status"`
	VendorSeverity      string          `json:"vendorSeverity"`
	FirstDetectedAt     *time.Time      `json:"firstDetectedAt"`
	LastDetectedAt      *time.Time      `json:"lastDetectedAt"`
	ResolvedAt          *time.Time      `json:"resolvedAt"`
	Description         string          `json:"description"`
	Remediation         string          `json:"remediation"`
	DetailedName        string          `json:"detailedName"`
	Version             string          `json:"version"`
	FixedVersion        string          `json:"fixedVersion"`
	DetectionMethod     string          `json:"detectionMethod"`
	LocationPath        string          `json:"locationPath"`
	ResolutionReason    string          `json:"resolutionReason"`
	VulnerableAsset     json.RawMessage `json:"vulnerableAsset"`
}

// VulnerabilityFindingsResponse represents the paginated response
type VulnerabilityFindingsResponse struct {
	VulnerabilityFindings struct {
		Nodes    []VulnerabilityFinding `json:"nodes"`
		PageInfo PageInfo               `json:"pageInfo"`
	} `json:"vulnerabilityFindings"`
}

// Vulnerability represents a vulnerability definition (CVE entry)
type Vulnerability struct {
	ID                string     `json:"id"`
	ExternalID        string     `json:"externalId"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	PublishedAt       *time.Time `json:"publishedAt"`
	Severity          string     `json:"severity"`
	HasCisaKevExploit bool       `json:"hasCisaKevExploit"`
	SourceURL         string     `json:"sourceUrl"`
	SourceFeeds       []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"sourceFeeds"`
}

// VulnerabilitiesResponse represents the paginated response
type VulnerabilitiesResponse struct {
	Vulnerabilities struct {
		Nodes    []Vulnerability `json:"nodes"`
		PageInfo PageInfo        `json:"pageInfo"`
	} `json:"vulnerabilities"`
}

// GraphEntity represents a Wiz graph entity from graphSearch
type GraphEntity struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Type       string          `json:"type"`
	Properties json.RawMessage `json:"properties"`
}

// GraphSearchNode wraps entities returned by graphSearch
type GraphSearchNode struct {
	Entities []GraphEntity `json:"entities"`
}

// GraphSearchResponse represents the paginated graphSearch response
type GraphSearchResponse struct {
	GraphSearch struct {
		TotalCount *int              `json:"totalCount"`
		Nodes      []GraphSearchNode `json:"nodes"`
		PageInfo   PageInfo          `json:"pageInfo"`
	} `json:"graphSearch"`
}
