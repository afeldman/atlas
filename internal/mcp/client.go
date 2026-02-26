package mcp

import (
	"net/http"
	"time"
)

// MCPClient handles communication with MCP servers
type MCPClient struct {
	serverURL  string
	httpClient *http.Client
	timeout    time.Duration
}

// NewMCPClient creates a new MCP client
func NewMCPClient(serverURL string) *MCPClient {
	return &MCPClient{
		serverURL: serverURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
		timeout: 5 * time.Minute,
	}
}

