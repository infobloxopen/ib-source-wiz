package wiz

import (
	"strings"
	"testing"
)

// TestQueriesAreReadOnly ensures no mutations exist in query constants.
func TestQueriesAreReadOnly(t *testing.T) {
	queries := map[string]string{
		"VulnerabilityFindingsQuery": VulnerabilityFindingsQuery,
		"VulnerabilitiesQuery":       VulnerabilitiesQuery,
		"GraphInventoryQuery":        GraphInventoryQuery,
		"ContainerImageLayersQuery":  ContainerImageLayersQuery,
	}

	for name, q := range queries {
		if strings.Contains(q, "mutation ") || strings.Contains(q, "mutation\n") {
			t.Errorf("query %s contains a mutation — all Wiz queries must be read-only", name)
		}
		if !strings.Contains(q, "query ") && !strings.Contains(q, "query\n") {
			t.Errorf("query %s does not start with 'query' — unexpected operation type", name)
		}
	}
}
