package resources

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/message"

	"github.com/infobloxopen/ibcq-source-wiz/internal/wiz"
)

func TestResolvePods(t *testing.T) {
	q := newMockQuerier(10)

	q.addResponse(wiz.GraphSearchResponse{
		GraphSearch: struct {
			TotalCount *int                  `json:"totalCount"`
			Nodes      []wiz.GraphSearchNode `json:"nodes"`
			PageInfo   wiz.PageInfo          `json:"pageInfo"`
		}{
			Nodes: []wiz.GraphSearchNode{
				{
					Entities: []wiz.GraphEntity{
						{
							ID:   "pod-1",
							Name: "web-server-abc123",
							Type: "POD",
							Properties: json.RawMessage(`{
								"external_id": "ext-pod-1",
								"namespace": "default",
								"nodeName": "node-1",
								"clusterExternalId": "cluster-1",
								"imageExternalId": "img-1",
								"status": "Running"
							}`),
						},
						{
							ID:   "pod-2",
							Name: "api-gateway-def456",
							Type: "POD",
							Properties: json.RawMessage(`{
								"namespace": "kube-system",
								"status": "Running"
							}`),
						},
					},
				},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := Pods()
	ch := make(chan message.SyncMessage, 10)

	resolver := resolveInventory("POD")
	err := resolver(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	var inserts int
	for msg := range ch {
		if insert, ok := msg.(*message.SyncInsert); ok {
			inserts++
			if insert.Record.NumRows() != 2 {
				t.Errorf("expected 2 pod rows, got %d", insert.Record.NumRows())
			}
		}
	}
	if inserts != 1 {
		t.Errorf("expected 1 insert, got %d", inserts)
	}
}

func TestPodsTableSchema(t *testing.T) {
	table := Pods()
	if table.Name != "wiz_pods" {
		t.Errorf("expected table name 'wiz_pods', got %q", table.Name)
	}

	expectedCols := []string{
		"id", "external_id", "name", "namespace", "node_name",
		"cluster_external_id", "image_external_id", "status", "raw_json",
	}

	if len(table.Columns) != len(expectedCols) {
		t.Fatalf("expected %d columns, got %d", len(expectedCols), len(table.Columns))
	}

	for i, expected := range expectedCols {
		if table.Columns[i].Name != expected {
			t.Errorf("column %d: expected %q, got %q", i, expected, table.Columns[i].Name)
		}
	}
}
