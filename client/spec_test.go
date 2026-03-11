package client

import (
	"testing"
)

func TestSpecSetDefaults(t *testing.T) {
	s := Spec{}
	s.SetDefaults()

	if s.PageSize != 100 {
		t.Errorf("expected page_size=100, got %d", s.PageSize)
	}
	if s.MaxRetries != 5 {
		t.Errorf("expected max_retries=5, got %d", s.MaxRetries)
	}
	if s.RequestTimeout != "10m" {
		t.Errorf("expected request_timeout=10m, got %s", s.RequestTimeout)
	}
}

func TestSpecValidate_AuthFile(t *testing.T) {
	s := Spec{AuthFile: "/some/path"}
	s.SetDefaults()
	if err := s.Validate(); err != nil {
		t.Errorf("expected valid spec with auth_file, got: %v", err)
	}
}

func TestSpecValidate_ClientCreds(t *testing.T) {
	s := Spec{
		ClientID:        "id",
		ClientSecret:    "secret",
		GraphQLEndpoint: "https://api.us1.app.wiz.io/graphql",
		TokenURL:        "https://auth.app.wiz.io/oauth/token",
	}
	s.SetDefaults()
	if err := s.Validate(); err != nil {
		t.Errorf("expected valid spec with client creds, got: %v", err)
	}
}

func TestSpecValidate_MissingAuth(t *testing.T) {
	s := Spec{}
	s.SetDefaults()
	if err := s.Validate(); err == nil {
		t.Error("expected error for missing auth, got nil")
	}
}

func TestSpecValidate_MissingEndpoint(t *testing.T) {
	s := Spec{
		ClientID:     "id",
		ClientSecret: "secret",
		TokenURL:     "https://auth.app.wiz.io/oauth/token",
	}
	s.SetDefaults()
	if err := s.Validate(); err == nil {
		t.Error("expected error for missing endpoint, got nil")
	}
}

func TestSpecPageSizeCap(t *testing.T) {
	s := Spec{PageSize: 1000}
	s.SetDefaults()
	if s.PageSize != 500 {
		t.Errorf("expected page_size capped at 500, got %d", s.PageSize)
	}
}
