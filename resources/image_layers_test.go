package resources

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/cloudquery/plugin-sdk/v4/message"

	"github.com/infobloxopen/ibcq-source-wiz/internal/wiz"
)

func TestResolveImageLayers_WithLayers(t *testing.T) {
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
							ID:   "img-1",
							Name: "nginx:latest",
							Type: "CONTAINER_IMAGE",
							Properties: json.RawMessage(`{
								"digest": "sha256:abc123",
								"layers": [
									{"digest": "sha256:layer1", "mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "size": 1024},
									{"digest": "sha256:layer2", "mediaType": "application/vnd.oci.image.layer.v1.tar+gzip", "size": 2048}
								]
							}`),
						},
					},
				},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := ImageLayers()
	ch := make(chan message.SyncMessage, 10)

	err := resolveImageLayers(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	var inserts int
	for msg := range ch {
		if insert, ok := msg.(*message.SyncInsert); ok {
			inserts++
			if insert.Record.NumRows() != 2 {
				t.Errorf("expected 2 rows (layers), got %d", insert.Record.NumRows())
			}
		}
	}
	if inserts != 1 {
		t.Errorf("expected 1 insert message, got %d", inserts)
	}
}

func TestResolveImageLayers_NoLayers(t *testing.T) {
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
							ID:         "img-1",
							Name:       "nginx:latest",
							Type:       "CONTAINER_IMAGE",
							Properties: json.RawMessage(`{"digest": "sha256:abc123"}`),
						},
					},
				},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := ImageLayers()
	ch := make(chan message.SyncMessage, 10)

	err := resolveImageLayers(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	// Images with no layers should not produce inserts (0-row records are skipped)
	var inserts int
	for msg := range ch {
		if _, ok := msg.(*message.SyncInsert); ok {
			inserts++
		}
	}
	// The record has 0 rows so we skip it
	if inserts != 0 {
		t.Errorf("expected 0 insert for image with no layers, got %d", inserts)
	}
}

func TestResolveImageLayers_NestedLayerPaths(t *testing.T) {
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
							ID:   "img-2",
							Name: "app:v1",
							Type: "CONTAINER_IMAGE",
							Properties: json.RawMessage(`{
								"imageConfig": {
									"layers": [
										{"digest": "sha256:nested1", "size": 512}
									]
								}
							}`),
						},
					},
				},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := ImageLayers()
	ch := make(chan message.SyncMessage, 10)

	err := resolveImageLayers(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	var inserts int
	for msg := range ch {
		if insert, ok := msg.(*message.SyncInsert); ok {
			inserts++
			if insert.Record.NumRows() != 1 {
				t.Errorf("expected 1 row for nested layer, got %d", insert.Record.NumRows())
			}
		}
	}
	if inserts != 1 {
		t.Errorf("expected 1 insert, got %d", inserts)
	}
}

func TestResolveImageLayers_ProjectFilter(t *testing.T) {
	q := newMockQuerier(10)
	q.projectIDs = []string{"proj-layers"}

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

	table := ImageLayers()
	ch := make(chan message.SyncMessage, 10)

	err := resolveImageLayers(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	queryInput, ok := q.queries[0].Variables["query"].(map[string]any)
	if !ok {
		t.Fatal("expected query variable")
	}
	where, ok := queryInput["where"].(map[string]any)
	if !ok {
		t.Fatal("expected where clause for project filter")
	}
	if _, ok := where["projectId"]; !ok {
		t.Error("expected projectId in where clause")
	}
}

func TestExtractLayers(t *testing.T) {
	tests := []struct {
		name     string
		props    map[string]any
		expected int
	}{
		{
			name:     "direct layers",
			props:    map[string]any{"layers": []any{map[string]any{"digest": "a"}, map[string]any{"digest": "b"}}},
			expected: 2,
		},
		{
			name:     "imageConfig layers",
			props:    map[string]any{"imageConfig": map[string]any{"layers": []any{map[string]any{"digest": "a"}}}},
			expected: 1,
		},
		{
			name:     "scanResults layers",
			props:    map[string]any{"scanResults": map[string]any{"layers": []any{map[string]any{"digest": "a"}}}},
			expected: 1,
		},
		{
			name:     "no layers",
			props:    map[string]any{"digest": "sha256:abc"},
			expected: 0,
		},
		{
			name:     "empty props",
			props:    map[string]any{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			layers := extractLayers(tt.props)
			if len(layers) != tt.expected {
				t.Errorf("expected %d layers, got %d", tt.expected, len(layers))
			}
		})
	}
}
