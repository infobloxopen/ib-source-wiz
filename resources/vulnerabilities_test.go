package resources

import (
	"context"
	"testing"
	"time"

	"github.com/cloudquery/plugin-sdk/v4/message"

	"github.com/infobloxopen/ibcq-source-wiz/internal/wiz"
)

func TestResolveVulnerabilities_SinglePage(t *testing.T) {
	q := newMockQuerier(10)

	published := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	q.addResponse(wiz.VulnerabilitiesResponse{
		Vulnerabilities: struct {
			Nodes    []wiz.Vulnerability `json:"nodes"`
			PageInfo wiz.PageInfo        `json:"pageInfo"`
		}{
			Nodes: []wiz.Vulnerability{
				{
					ID:          "v1",
					ExternalID:  "CVE-2024-0001",
					Name:        "CVE-2024-0001",
					Severity:    "HIGH",
					PublishedAt: &published,
				},
			},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := Vulnerabilities()
	ch := make(chan message.SyncMessage, 10)

	err := resolveVulnerabilities(context.Background(), q, table, ch)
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

func TestResolveVulnerabilities_ProjectFilter(t *testing.T) {
	q := newMockQuerier(10)
	q.projectIDs = []string{"proj-abc"}

	q.addResponse(wiz.VulnerabilitiesResponse{
		Vulnerabilities: struct {
			Nodes    []wiz.Vulnerability `json:"nodes"`
			PageInfo wiz.PageInfo        `json:"pageInfo"`
		}{
			Nodes:    []wiz.Vulnerability{},
			PageInfo: wiz.PageInfo{HasNextPage: false},
		},
	})

	table := Vulnerabilities()
	ch := make(chan message.SyncMessage, 10)

	err := resolveVulnerabilities(context.Background(), q, table, ch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	close(ch)

	if len(q.queries) != 1 {
		t.Fatalf("expected 1 query, got %d", len(q.queries))
	}

	filterBy, ok := q.queries[0].Variables["filterBy"].(map[string]any)
	if !ok {
		t.Fatal("expected filterBy in variables")
	}
	pids, ok := filterBy["projectId"].([]string)
	if !ok || len(pids) != 1 || pids[0] != "proj-abc" {
		t.Errorf("unexpected projectId filter: %v", filterBy)
	}
}
