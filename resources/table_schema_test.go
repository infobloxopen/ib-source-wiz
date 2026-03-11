package resources

import (
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/schema"
)

// TestAllTablesHavePrimaryKeyComponents verifies every table has at least one
// PrimaryKeyComponent column, ensuring _cq_id is deterministic (stable across syncs).
func TestAllTablesHavePrimaryKeyComponents(t *testing.T) {
	tables := map[string]*schema.Table{
		"wiz_vulnerability_findings": VulnerabilityFindings(),
		"wiz_vulnerabilities":        Vulnerabilities(),
		"wiz_kubernetes_clusters":    KubernetesClusters(),
		"wiz_container_images":       ContainerImages(),
		"wiz_containers":             Containers(),
		"wiz_pods":                   Pods(),
		"wiz_image_layers":           ImageLayers(),
	}

	for name, table := range tables {
		var pkComponents []string
		for _, col := range table.Columns {
			if col.PrimaryKeyComponent {
				pkComponents = append(pkComponents, col.Name)
			}
		}
		if len(pkComponents) == 0 {
			t.Errorf("table %s has no PrimaryKeyComponent columns — _cq_id will be random, not stable", name)
		}
		t.Logf("table %s: PrimaryKeyComponent columns = %v", name, pkComponents)
	}
}

// TestSingleIDTablesHaveCorrectPKComponent verifies tables keyed by a Wiz `id`
// field use exactly that one column as the PrimaryKeyComponent.
func TestSingleIDTablesHaveCorrectPKComponent(t *testing.T) {
	singleIDTables := []*schema.Table{
		VulnerabilityFindings(),
		Vulnerabilities(),
		KubernetesClusters(),
		ContainerImages(),
		Containers(),
		Pods(),
	}

	for _, table := range singleIDTables {
		var components []string
		for _, col := range table.Columns {
			if col.PrimaryKeyComponent {
				components = append(components, col.Name)
			}
		}
		if len(components) != 1 || components[0] != "id" {
			t.Errorf("table %s: expected exactly ['id'] as PrimaryKeyComponent, got %v", table.Name, components)
		}
	}
}

// TestImageLayersCompositeKey verifies wiz_image_layers uses a composite key
// of (image_id, layer_digest, order_index) for deterministic _cq_id.
func TestImageLayersCompositeKey(t *testing.T) {
	table := ImageLayers()

	expected := map[string]bool{
		"image_id":     true,
		"layer_digest": true,
		"order_index":  true,
	}

	var components []string
	for _, col := range table.Columns {
		if col.PrimaryKeyComponent {
			components = append(components, col.Name)
			if !expected[col.Name] {
				t.Errorf("unexpected PrimaryKeyComponent column %q in wiz_image_layers", col.Name)
			}
		}
	}

	if len(components) != len(expected) {
		t.Errorf("expected %d PrimaryKeyComponent columns, got %d: %v", len(expected), len(components), components)
	}
}

// TestAllPrimaryKeyColumnsAreNotNull ensures every PrimaryKey column is also NotNull.
func TestAllPrimaryKeyColumnsAreNotNull(t *testing.T) {
	tables := []*schema.Table{
		VulnerabilityFindings(),
		Vulnerabilities(),
		KubernetesClusters(),
		ContainerImages(),
		Containers(),
		Pods(),
		ImageLayers(),
	}

	for _, table := range tables {
		for _, col := range table.Columns {
			if col.PrimaryKey && !col.NotNull {
				t.Errorf("table %s: PrimaryKey column %q must also be NotNull", table.Name, col.Name)
			}
		}
	}
}
