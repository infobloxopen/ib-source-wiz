package client

import (
	"fmt"
	"time"
)

type Spec struct {
	// Auth: either provide client credentials or a path to wiz auth.json
	GraphQLEndpoint string `json:"graphql_endpoint"`
	TokenURL        string `json:"token_url"`
	Audience        string `json:"audience"`
	ClientID        string `json:"client_id"`
	ClientSecret    string `json:"client_secret"`

	// Alternative: path to wizcli auth.json (for local dev)
	AuthFile string `json:"auth_file"`

	// Filtering
	ProjectIDs []string `json:"project_ids"`

	// Pagination & timeouts
	PageSize       int    `json:"page_size"`
	MaxRetries     int    `json:"max_retries"`
	RequestTimeout string `json:"request_timeout"`
}

func (s *Spec) SetDefaults() {
	if s.PageSize == 0 {
		s.PageSize = 100
	}
	if s.MaxRetries == 0 {
		s.MaxRetries = 5
	}
	if s.RequestTimeout == "" {
		s.RequestTimeout = "10m"
	}
	if s.PageSize > 500 {
		s.PageSize = 500
	}
}

func (s *Spec) Validate() error {
	hasClientCreds := s.ClientID != "" && s.ClientSecret != ""
	hasAuthFile := s.AuthFile != ""

	if !hasClientCreds && !hasAuthFile {
		return fmt.Errorf("either (client_id + client_secret) or auth_file must be provided")
	}

	if hasClientCreds {
		if s.GraphQLEndpoint == "" {
			return fmt.Errorf("graphql_endpoint is required when using client credentials")
		}
		if s.TokenURL == "" {
			return fmt.Errorf("token_url is required when using client credentials")
		}
	}

	if _, err := time.ParseDuration(s.RequestTimeout); err != nil {
		return fmt.Errorf("invalid request_timeout %q: %w", s.RequestTimeout, err)
	}

	return nil
}
