package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cloudquery/plugin-sdk/v4/message"
	"github.com/cloudquery/plugin-sdk/v4/plugin"
	"github.com/cloudquery/plugin-sdk/v4/schema"
	"github.com/cloudquery/plugin-sdk/v4/state"
	"github.com/rs/zerolog"

	"github.com/infobloxopen/ibcq-source-wiz/resources"
)

// Client implements the CloudQuery SourceClient interface for Wiz.
type Client struct {
	plugin.UnimplementedDestination

	Logger      zerolog.Logger
	Spec        Spec
	Endpoint    string
	Token       string
	HTTP        *http.Client
	stateClient state.Client
}

// Configure is the NewClientFunc that the plugin SDK calls to create a Client.
func Configure(ctx context.Context, logger zerolog.Logger, specBytes []byte, opts plugin.NewClientOptions) (plugin.Client, error) {
	if opts.NoConnection {
		return &Client{Logger: logger}, nil
	}

	var spec Spec
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		return nil, fmt.Errorf("parsing spec: %w", err)
	}

	spec.SetDefaults()
	if err := spec.Validate(); err != nil {
		return nil, fmt.Errorf("validating spec: %w", err)
	}

	var token, endpoint string
	var err error

	if spec.AuthFile != "" {
		token, endpoint, err = loadAuthFile(spec.AuthFile)
		if err != nil {
			return nil, fmt.Errorf("loading auth file: %w", err)
		}
		logger.Info().Str("endpoint", endpoint).Msg("authenticated via auth file")
	} else {
		endpoint = spec.GraphQLEndpoint
		token, err = fetchOAuthToken(spec.TokenURL, spec.ClientID, spec.ClientSecret, spec.Audience)
		if err != nil {
			return nil, fmt.Errorf("oauth token exchange: %w", err)
		}
		logger.Info().Str("endpoint", endpoint).Msg("authenticated via client credentials")
	}

	timeout, _ := time.ParseDuration(spec.RequestTimeout)

	return &Client{
		Logger:   logger,
		Spec:     spec,
		Endpoint: endpoint,
		Token:    token,
		HTTP: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// ID returns a unique identifier for this client instance.
func (c *Client) ID() string {
	return "ibcq-source-wiz"
}

// Tables returns the static list of Wiz tables.
func (c *Client) Tables(ctx context.Context, options plugin.TableOptions) (schema.Tables, error) {
	tables := allTables()

	filtered, err := tables.FilterDfs(options.Tables, options.SkipTables, options.SkipDependentTables)
	if err != nil {
		return nil, fmt.Errorf("filtering tables: %w", err)
	}
	return filtered, nil
}

func allTables() schema.Tables {
	return schema.Tables{
		resources.VulnerabilityFindings(),
		resources.Vulnerabilities(),
		resources.KubernetesClusters(),
		resources.ContainerImages(),
		resources.Containers(),
		resources.Pods(),
		resources.ImageLayers(),
	}
}

// Sync streams data from Wiz to the destination.
func (c *Client) Sync(ctx context.Context, options plugin.SyncOptions, res chan<- message.SyncMessage) error {
	// Initialize state client for incremental sync
	stateClient, err := state.NewConnectedClient(ctx, options.BackendOptions)
	if err != nil {
		return fmt.Errorf("initializing state backend: %w", err)
	}
	defer func() {
		if err := stateClient.Close(); err != nil {
			c.Logger.Warn().Err(err).Msg("failed to close state client")
		}
	}()
	c.stateClient = stateClient

	tables, err := c.Tables(ctx, plugin.TableOptions{
		Tables:              options.Tables,
		SkipTables:          options.SkipTables,
		SkipDependentTables: options.SkipDependentTables,
	})
	if err != nil {
		return fmt.Errorf("getting tables: %w", err)
	}

	for _, table := range tables {
		if err := ctx.Err(); err != nil {
			return err
		}

		c.Logger.Info().Str("table", table.Name).Msg("syncing table")
		res <- &message.SyncMigrateTable{Table: table}

		resolver := resources.GetResolver(table.Name)
		if resolver == nil {
			c.Logger.Warn().Str("table", table.Name).Msg("no resolver found, skipping")
			continue
		}

		if err := resolver(ctx, c, table, res); err != nil {
			return fmt.Errorf("syncing table %s: %w", table.Name, err)
		}
	}

	if err := stateClient.Flush(ctx); err != nil {
		c.Logger.Warn().Err(err).Msg("failed to flush state backend")
	}

	c.Logger.Info().Msg("sync complete")
	return nil
}

// Close releases resources held by the client.
func (c *Client) Close(ctx context.Context) error {
	return nil
}

// PageSize returns the configured page size for GraphQL pagination.
func (c *Client) PageSize() int {
	return c.Spec.PageSize
}

// ProjectIDs returns the configured project ID filter.
func (c *Client) ProjectIDs() []string {
	return c.Spec.ProjectIDs
}

// GetStateKey retrieves a cursor value from the state backend.
func (c *Client) GetStateKey(ctx context.Context, key string) (string, error) {
	if c.stateClient == nil {
		return "", nil
	}
	return c.stateClient.GetKey(ctx, key)
}

// SetStateKey stores a cursor value in the state backend.
func (c *Client) SetStateKey(ctx context.Context, key string, value string) error {
	if c.stateClient == nil {
		return nil
	}
	return c.stateClient.SetKey(ctx, key, value)
}

// GraphQLRequest represents a read-only GraphQL query request.
type GraphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

// GraphQLResponse represents a generic GraphQL response.
type GraphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// Query executes a read-only GraphQL query against the Wiz API.
// This method MUST only be used for queries, never mutations.
func (c *Client) Query(ctx context.Context, query string, variables map[string]any) (json.RawMessage, error) {
	bodyBytes, err := json.Marshal(GraphQLRequest{
		Query:     query,
		Variables: variables,
	})
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wiz API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var gqlResp GraphQLResponse
	if err := json.Unmarshal(respBody, &gqlResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("wiz GraphQL error: %s", gqlResp.Errors[0].Message)
	}

	return gqlResp.Data, nil
}
