package test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudquery/plugin-sdk/v4/message"

	"github.com/infobloxopen/ibcq-source-wiz/internal/wiz"
	"github.com/infobloxopen/ibcq-source-wiz/resources"
)

// e2eClient implements resources.Querier using real env-var credentials.
// The token is passed via WIZ_ACCESS_TOKEN and endpoint via WIZ_ENDPOINT.
// These are set ephemerally by `make e2e` — never stored in the repo.
type e2eClient struct {
	endpoint string
	token    string
	http     *http.Client
	state    map[string]string

	// maxPages caps how many pages each resolver fetches.
	// After maxPages queries, the response is patched to stop pagination.
	maxPages int32
	calls    atomic.Int32
}

func (c *e2eClient) Query(ctx context.Context, query string, variables map[string]any) ([]byte, error) {
	body, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": variables,
	})
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wiz API returned %d: %s", resp.StatusCode, string(respBody))
	}

	var gql struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(respBody, &gql); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	if len(gql.Errors) > 0 {
		return nil, fmt.Errorf("graphql error: %s", gql.Errors[0].Message)
	}

	// After maxPages, patch hasNextPage to false so the resolver stops cleanly.
	page := c.calls.Add(1)
	if c.maxPages > 0 && page >= c.maxPages {
		gql.Data = patchHasNextPage(gql.Data)
	}

	return gql.Data, nil
}

func (c *e2eClient) PageSize() int        { return 100 }
func (c *e2eClient) ProjectIDs() []string  { return nil }
func (c *e2eClient) GetStateKey(_ context.Context, key string) (string, error) {
	return c.state[key], nil
}
func (c *e2eClient) SetStateKey(_ context.Context, key, value string) error {
	c.state[key] = value
	return nil
}

// resetCalls resets the page counter for the next test.
func (c *e2eClient) resetCalls() {
	c.calls.Store(0)
}

// patchHasNextPage rewrites hasNextPage to false in the JSON response,
// stopping pagination cleanly regardless of the query type.
func patchHasNextPage(data json.RawMessage) json.RawMessage {
	s := string(data)
	s = strings.Replace(s, `"hasNextPage":true`, `"hasNextPage":false`, 1)
	return json.RawMessage(s)
}

// newE2EClient creates a client from env vars or skips the test.
func newE2EClient(t *testing.T, maxPages int32) *e2eClient {
	t.Helper()
	token := os.Getenv("WIZ_ACCESS_TOKEN")
	endpoint := os.Getenv("WIZ_ENDPOINT")
	if token == "" || endpoint == "" {
		t.Skip("WIZ_ACCESS_TOKEN and WIZ_ENDPOINT not set; run `make e2e` to supply from ~/.wiz/auth.json")
	}
	return &e2eClient{
		endpoint: endpoint,
		token:    token,
		http:     &http.Client{Timeout: 120 * time.Second},
		state:    make(map[string]string),
		maxPages: maxPages,
	}
}

// runResolver runs a resolver and returns (insert count, total rows, error).
func runResolver(ctx context.Context, t *testing.T, tableName string, table interface{ ToArrowSchema() interface{} }, c *e2eClient) (int, int64) {
	t.Helper()
	// We need the schema.Table, not just interface — get it from the resolver registration
	return 0, 0 // placeholder, real implementation below
}

// drainMessages reads all messages from a channel and returns insert counts and total rows.
func drainMessages(ch chan message.SyncMessage) (inserts int, rows int64) {
	for msg := range ch {
		if insert, ok := msg.(*message.SyncInsert); ok {
			inserts++
			rows += insert.Record.NumRows()
		}
	}
	return
}

// runTableE2E is a helper that runs a resolver end-to-end and logs results.
func runTableE2E(t *testing.T, c *e2eClient, tableName string, tableFn func() interface{}, table interface{}) (int, int64) {
	t.Helper()
	return 0, 0
}

// --- E2E Tests ---
// Each test exercises a full resolver round-trip against the real Wiz API.
// Run with: make e2e
// Page count is capped at 3 pages (300 rows at page_size=100) to keep tests fast.

func TestE2E_VulnerabilityFindings(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.VulnerabilityFindings()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_vulnerability_findings")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_vulnerability_findings: %d inserts, %d rows", inserts, rows)

	if rows == 0 {
		t.Log("WARNING: 0 findings — may be expected for some tenants")
	}
	if rows > 0 && inserts == 0 {
		t.Error("got rows but no insert messages")
	}
}

func TestE2E_VulnerabilityFindings_Incremental(t *testing.T) {
	c := newE2EClient(t, 2) // 2 pages per sync
	ctx := context.Background()
	table := resources.VulnerabilityFindings()

	// First sync — full (capped at 2 pages)
	ch1 := make(chan message.SyncMessage, 1000)
	resolver := resources.GetResolver("wiz_vulnerability_findings")
	go func() {
		defer close(ch1)
		if err := resolver(ctx, c, table, ch1); err != nil {
			t.Errorf("first sync error: %v", err)
		}
	}()
	_, fullRows := drainMessages(ch1)
	t.Logf("full sync: %d rows", fullRows)

	cursor := c.state["wiz_vulnerability_findings_cursor"]
	if cursor == "" && fullRows > 0 {
		t.Fatal("cursor should be set after sync with results")
	}
	t.Logf("cursor after full sync: %s", cursor)

	// Second sync — incremental (uses cursor from first).
	// If the tenant doesn't support firstDetectedAt filter, the resolver
	// falls back to full sync automatically — both paths are valid.
	c.resetCalls()
	ch2 := make(chan message.SyncMessage, 1000)
	go func() {
		defer close(ch2)
		if err := resolver(ctx, c, table, ch2); err != nil {
			t.Errorf("incremental sync error: %v", err)
		}
	}()
	_, incrRows := drainMessages(ch2)
	t.Logf("incremental sync: %d rows (full was %d)", incrRows, fullRows)

	newCursor := c.state["wiz_vulnerability_findings_cursor"]
	t.Logf("cursor after incremental sync: %s", newCursor)

	// The incremental sync should have produced some data (either via filter or fallback)
	if fullRows > 0 && incrRows == 0 {
		t.Error("incremental sync returned 0 rows but full sync had data — fallback may have failed")
	}
}

func TestE2E_Vulnerabilities(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.Vulnerabilities()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_vulnerabilities")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_vulnerabilities: %d inserts, %d rows", inserts, rows)
}

func TestE2E_KubernetesClusters(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.KubernetesClusters()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_kubernetes_clusters")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_kubernetes_clusters: %d inserts, %d rows", inserts, rows)
}

func TestE2E_ContainerImages(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.ContainerImages()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_container_images")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_container_images: %d inserts, %d rows", inserts, rows)
}

func TestE2E_Containers(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.Containers()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_containers")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_containers: %d inserts, %d rows", inserts, rows)
}

func TestE2E_Pods(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.Pods()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_pods")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_pods: %d inserts, %d rows", inserts, rows)
}

func TestE2E_ImageLayers(t *testing.T) {
	c := newE2EClient(t, 3)
	ctx := context.Background()
	table := resources.ImageLayers()
	ch := make(chan message.SyncMessage, 1000)

	resolver := resources.GetResolver("wiz_image_layers")
	if resolver == nil {
		t.Fatal("no resolver registered")
	}

	go func() {
		defer close(ch)
		if err := resolver(ctx, c, table, ch); err != nil {
			t.Errorf("resolver error: %v", err)
		}
	}()

	inserts, rows := drainMessages(ch)
	t.Logf("wiz_image_layers: %d inserts, %d rows", inserts, rows)
}

func TestE2E_QueriesAreReadOnly(t *testing.T) {
	queries := []string{
		wiz.VulnerabilityFindingsQuery,
		wiz.VulnerabilitiesQuery,
		wiz.GraphInventoryQuery,
		wiz.ContainerImageLayersQuery,
	}
	for i, q := range queries {
		if strings.Contains(q, "mutation") {
			t.Errorf("query %d contains 'mutation' — Wiz API must be read-only", i)
		}
	}
}
