package resources

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/message"

	"github.com/infobloxopen/ibcq-source-wiz/internal/wiz"
)

func TestResolveInventory_KubernetesClusters(t *testing.T) {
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
							ID:   "cluster-1",
							Name: "prod-cluster",
							Type: "KUBERNETES_CLUSTER",
							Properties: json.RawMessage(`{
								"external_id": "ext-1",
								"status": "Active",
								"cloudPlatform": "AWS",
								"region": "us-east-1"
							}`),
						},
					},
				},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := KubernetesClusters()
	ch := make(chan message.SyncMessage, 10)

	resolver := resolveInventory("KUBERNETES_CLUSTER")
	err := resolver(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	var inserts int
	for msg := range ch {
		if _, ok := msg.(*message.SyncInsert); ok {
			inserts++
		}
	}
	if inserts != 1 {
		t.Errorf("expected 1 insert, got %d", inserts)
	}
}

func TestResolveInventory_ProjectFilter(t *testing.T) {
	q := newMockQuerier(10)
	q.projectIDs = []string{"proj-x"}

	q.addResponse(wiz.GraphSearchResponse{
		GraphSearch: struct {
			TotalCount *int                  `json:"totalCount"`
			Nodes      []wiz.GraphSearchNode `json:"nodes"`
			PageInfo   wiz.PageInfo          `json:"pageInfo"`
		}{
			Nodes:    []wiz.GraphSearchNode{},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := Containers()
	ch := make(chan message.SyncMessage, 10)

	resolver := resolveInventory("CONTAINER")
	err := resolver(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	if len(q.queries) != 1 {
		t.Fatalf("expected 1 query, got %d", len(q.queries))
	}

	// Verify project filter was sent in the query input
	queryInput, ok := q.queries[0].Variables["query"].(map[string]any)
	if !ok {
		t.Fatal("expected query variable")
	}
	where, ok := queryInput["where"].(map[string]any)
	if !ok {
		t.Fatal("expected where clause for project filter")
	}
	pid, ok := where["projectId"].(map[string]any)
	if !ok {
		t.Fatal("expected projectId in where")
	}
	equals, ok := pid["EQUALS"].([]string)
	if !ok || len(equals) != 1 || equals[0] != "proj-x" {
		t.Errorf("unexpected project filter: %v", pid)
	}
}

func TestResolveInventory_Pagination(t *testing.T) {
	q := newMockQuerier(1)

	q.addResponse(wiz.GraphSearchResponse{
		GraphSearch: struct {
			TotalCount *int                  `json:"totalCount"`
			Nodes      []wiz.GraphSearchNode `json:"nodes"`
			PageInfo   wiz.PageInfo          `json:"pageInfo"`
		}{
			Nodes: []wiz.GraphSearchNode{
				{Entities: []wiz.GraphEntity{{ID: "img-1", Name: "nginx", Type: "CONTAINER_IMAGE"}}},
			},
			PageInfo: wiz.PageInfo{HasNextPage: true, EndCursor: "c1"},
		},
	})
	q.addResponse(wiz.GraphSearchResponse{
		GraphSearch: struct {
			TotalCount *int                  `json:"totalCount"`
			Nodes      []wiz.GraphSearchNode `json:"nodes"`
			PageInfo   wiz.PageInfo          `json:"pageInfo"`
		}{
			Nodes: []wiz.GraphSearchNode{
				{Entities: []wiz.GraphEntity{{ID: "img-2", Name: "redis", Type: "CONTAINER_IMAGE"}}},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := ContainerImages()
	ch := make(chan message.SyncMessage, 10)

	resolver := resolveInventory("CONTAINER_IMAGE")
	err := resolver(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	if len(q.queries) != 2 {
		t.Fatalf("expected 2 queries for pagination, got %d", len(q.queries))
	}
	if q.queries[1].Variables["after"] != "c1" {
		t.Errorf("expected pagination cursor 'c1' in second query")
	}
}

func TestResolveInventory_EmptyResponse(t *testing.T) {
	q := newMockQuerier(10)

	q.addResponse(wiz.GraphSearchResponse{
		GraphSearch: struct {
			TotalCount *int                  `json:"totalCount"`
			Nodes      []wiz.GraphSearchNode `json:"nodes"`
			PageInfo   wiz.PageInfo          `json:"pageInfo"`
		}{
			Nodes:    []wiz.GraphSearchNode{},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := KubernetesClusters()
	ch := make(chan message.SyncMessage, 10)

	resolver := resolveInventory("KUBERNETES_CLUSTER")
	err := resolver(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	var count int
	for range ch {
		count++
	}
	if count != 0 {
		t.Errorf("expected 0 messages, got %d", count)
	}
}

func TestSnakeToCamel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"cloud_platform", "cloudPlatform"},
		{"external_id", "externalId"},
		{"name", "name"},
		{"cluster_external_id", "clusterExternalId"},
		{"image_tag", "imageTag"},
	}

	for _, tt := range tests {
		got := snakeToCamel(tt.input)
		if got != tt.expected {
			t.Errorf("snakeToCamel(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
