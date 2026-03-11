package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// mockQuerier implements the Querier interface for testing.
type mockQuerier struct {
	mu         sync.Mutex
	responses  []json.RawMessage
	callIndex  int
	queries    []capturedQuery
	pageSize   int
	projectIDs []string
	state      map[string]string
	// failOnCall causes the Nth call (1-indexed) to return an error.
	// 0 means no forced failure.
	failOnCall int
	totalCalls int
}

type capturedQuery struct {
	Query     string
	Variables map[string]any
}

func newMockQuerier(pageSize int) *mockQuerier {
	return &mockQuerier{
		pageSize: pageSize,
		state:    make(map[string]string),
	}
}

func (m *mockQuerier) addResponse(data any) {
	raw, err := json.Marshal(data)
	if err != nil {
		panic(fmt.Sprintf("mockQuerier.addResponse: %v", err))
	}
	m.responses = append(m.responses, raw)
}

func (m *mockQuerier) Query(_ context.Context, query string, variables map[string]any) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.totalCalls++
	m.queries = append(m.queries, capturedQuery{Query: query, Variables: variables})

	// Simulate a forced failure on the Nth call
	if m.failOnCall > 0 && m.totalCalls == m.failOnCall {
		return nil, fmt.Errorf("simulated error on call %d", m.totalCalls)
	}

	if m.callIndex >= len(m.responses) {
		return nil, fmt.Errorf("no more mock responses (call index %d)", m.callIndex)
	}
	resp := m.responses[m.callIndex]
	m.callIndex++
	return resp, nil
}

func (m *mockQuerier) PageSize() int {
	return m.pageSize
}

func (m *mockQuerier) ProjectIDs() []string {
	return m.projectIDs
}

func (m *mockQuerier) GetStateKey(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state[key], nil
}

func (m *mockQuerier) SetStateKey(_ context.Context, key string, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state[key] = value
	return nil
}
