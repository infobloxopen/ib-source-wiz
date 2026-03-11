package client

import (
	"testing"
)

func TestDataCenterToEndpoint(t *testing.T) {
	tests := []struct {
		dc       string
		expected string
	}{
		{"us1", "https://api.us1.app.wiz.io/graphql"},
		{"US1", "https://api.us1.app.wiz.io/graphql"},
		{"eu1", "https://api.eu1.app.wiz.io/graphql"},
		{"us17", "https://api.us17.app.wiz.io/graphql"},
		{"custom", "https://api.custom.app.wiz.io/graphql"},
	}

	for _, tt := range tests {
		got := dataCenterToEndpoint(tt.dc)
		if got != tt.expected {
			t.Errorf("dataCenterToEndpoint(%q) = %q, want %q", tt.dc, got, tt.expected)
		}
	}
}
