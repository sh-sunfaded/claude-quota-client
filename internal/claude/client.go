package claude

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	usageURL   = "https://api.anthropic.com/api/oauth/usage"
	betaHeader = "oauth-2025-04-20"
)

// UsageResponse represents the API response from the OAuth usage endpoint
type UsageResponse struct {
	FiveHour struct {
		Utilization float64   `json:"utilization"`
		ResetAt     time.Time `json:"reset_at"`
	} `json:"five_hour"`
	SevenDay struct {
		Utilization float64   `json:"utilization"`
		ResetAt     time.Time `json:"reset_at"`
	} `json:"seven_day"`
}

// Credentials represents the Claude CLI credentials file structure
// Supports both nested (claudeAiOauth) and flat (legacy) formats
type Credentials struct {
	ClaudeAIOAuth *OAuthTokens `json:"claudeAiOauth"`
	// Legacy flat structure
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	ExpiresAt    int64    `json:"expiresAt"`
	Scopes       []string `json:"scopes"`
}

type OAuthTokens struct {
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	ExpiresAt    int64    `json:"expiresAt"`
	Scopes       []string `json:"scopes"`
}

// GetAccessToken retrieves the OAuth access token from environment or credentials file
func GetAccessToken() (string, error) {
	// Priority 1: Environment variable
	if token := os.Getenv("CLAUDE_CODE_OAUTH_TOKEN"); token != "" {
		return token, nil
	}

	// Priority 2: Credentials file
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home dir: %w", err)
	}

	credPath := filepath.Join(home, ".claude", ".credentials.json")
	data, err := os.ReadFile(credPath)
	if err != nil {
		return "", fmt.Errorf("failed to read credentials file: %w", err)
	}

	var creds Credentials
	if err := json.Unmarshal(data, &creds); err != nil {
		return "", fmt.Errorf("failed to parse credentials: %w", err)
	}

	// Try nested structure first (newer CLI versions)
	if creds.ClaudeAIOAuth != nil && creds.ClaudeAIOAuth.AccessToken != "" {
		return creds.ClaudeAIOAuth.AccessToken, nil
	}

	// Fallback to flat structure (legacy)
	if creds.AccessToken != "" {
		return creds.AccessToken, nil
	}

	return "", fmt.Errorf("no access token found in credentials")
}

// GetUsage fetches the current usage statistics from the Anthropic API
func GetUsage() (*UsageResponse, error) {
	token, err := GetAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	req, err := http.NewRequest("GET", usageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-beta", betaHeader)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var usage UsageResponse
	if err := json.NewDecoder(resp.Body).Decode(&usage); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &usage, nil
}
