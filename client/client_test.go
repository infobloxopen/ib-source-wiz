package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientQuery_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("expected Bearer test-token authorization header")
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected application/json content type")
		}

		var req GraphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decoding request: %v", err)
		}

		if req.Query != "query { test }" {
			t.Errorf("expected query 'query { test }', got %q", req.Query)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(GraphQLResponse{
			Data: json.RawMessage(`{"test": "ok"}`),
		})
	}))
	defer server.Close()

	c := &Client{
		Endpoint: server.URL,
		Token:    "test-token",
		HTTP:     server.Client(),
		Spec:     Spec{PageSize: 50, ProjectIDs: []string{"p1"}},
	}

	data, err := c.Query(t.Context(), "query { test }", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var resp map[string]string
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("parsing response: %v", err)
	}
	if resp["test"] != "ok" {
		t.Errorf("expected test=ok, got %v", resp)
	}
}

func TestClientQuery_GraphQLError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"data":   nil,
			"errors": []map[string]string{{"message": "field not found"}},
		})
	}))
	defer server.Close()

	c := &Client{
		Endpoint: server.URL,
		Token:    "test-token",
		HTTP:     server.Client(),
	}

	_, err := c.Query(t.Context(), "query { bad }", nil)
	if err == nil {
		t.Error("expected error for GraphQL error response")
	}
}

func TestClientQuery_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("unauthorized"))
	}))
	defer server.Close()

	c := &Client{
		Endpoint: server.URL,
		Token:    "bad-token",
		HTTP:     server.Client(),
	}

	_, err := c.Query(t.Context(), "query { test }", nil)
	if err == nil {
		t.Error("expected error for 401 response")
	}
}

func TestClientProjectIDs(t *testing.T) {
	c := &Client{
		Spec: Spec{ProjectIDs: []string{"p1", "p2"}},
	}
	pids := c.ProjectIDs()
	if len(pids) != 2 || pids[0] != "p1" {
		t.Errorf("unexpected project IDs: %v", pids)
	}
}

func TestClientProjectIDs_Empty(t *testing.T) {
	c := &Client{}
	pids := c.ProjectIDs()
	if len(pids) != 0 {
		t.Errorf("expected empty project IDs, got %v", pids)
	}
}

func TestClientPageSize(t *testing.T) {
	c := &Client{Spec: Spec{PageSize: 200}}
	if c.PageSize() != 200 {
		t.Errorf("expected 200, got %d", c.PageSize())
	}
}

func TestClientStateKeys_NilStateClient(t *testing.T) {
	c := &Client{}

	val, err := c.GetStateKey(t.Context(), "key")
	if err != nil || val != "" {
		t.Errorf("expected empty string and no error for nil state client, got %q, %v", val, err)
	}

	err = c.SetStateKey(t.Context(), "key", "value")
	if err != nil {
		t.Errorf("expected no error for nil state client, got %v", err)
	}
}
