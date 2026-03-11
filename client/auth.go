package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// WizAuthFile represents the structure of ~/.wiz/auth.json written by wizcli
type WizAuthFile struct {
	GrantType       string `json:"grant_type"`
	ClientID        string `json:"client_id"`
	AccessToken     string `json:"access_token"`
	RefreshToken    string `json:"refresh_token"`
	TokenType       string `json:"token_type"`
	ExpiresAt       string `json:"expires_at"`
	DataCenter      string `json:"data_center"`
	TenantID        string `json:"tenant_id"`
	TenantShortID   string `json:"tenant_short_id"`
	TenantShortName string `json:"tenant_short_name"`
	ClientName      string `json:"client_name"`
	ClientEmail     string `json:"client_email"`
}

// dataCenterToEndpoint maps Wiz data center identifiers to their GraphQL endpoints
func dataCenterToEndpoint(dc string) string {
	dc = strings.ToLower(dc)
	switch dc {
	case "us1":
		return "https://api.us1.app.wiz.io/graphql"
	case "us2":
		return "https://api.us2.app.wiz.io/graphql"
	case "eu1":
		return "https://api.eu1.app.wiz.io/graphql"
	case "eu2":
		return "https://api.eu2.app.wiz.io/graphql"
	case "us17":
		return "https://api.us17.app.wiz.io/graphql"
	case "us20":
		return "https://api.us20.app.wiz.io/graphql"
	default:
		return fmt.Sprintf("https://api.%s.app.wiz.io/graphql", dc)
	}
}

// loadAuthFile reads a wizcli auth.json and returns the access token and endpoint
func loadAuthFile(path string) (token string, endpoint string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", fmt.Errorf("reading auth file: %w", err)
	}

	var auth WizAuthFile
	if err := json.Unmarshal(data, &auth); err != nil {
		return "", "", fmt.Errorf("parsing auth file: %w", err)
	}

	if auth.AccessToken == "" {
		return "", "", fmt.Errorf("auth file has no access_token; run 'wizcli auth' first")
	}

	// Check expiry
	if auth.ExpiresAt != "" {
		expiresAt, err := time.Parse(time.RFC3339Nano, auth.ExpiresAt)
		if err == nil && expiresAt.Before(time.Now()) {
			return "", "", fmt.Errorf("auth token expired at %s; run 'wizcli auth' to refresh", expiresAt)
		}
	}

	endpoint = dataCenterToEndpoint(auth.DataCenter)
	return auth.AccessToken, endpoint, nil
}

// fetchOAuthToken performs a client credentials OAuth token exchange
func fetchOAuthToken(tokenURL, clientID, clientSecret, audience string) (string, error) {
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
	}
	if audience != "" {
		form.Set("audience", audience)
	}

	resp, err := http.PostForm(tokenURL, form)
	if err != nil {
		return "", fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request returned status %d", resp.StatusCode)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decoding token response: %w", err)
	}

	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("empty access_token in token response")
	}

	return tokenResp.AccessToken, nil
}
