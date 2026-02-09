// Package http provides an MCP tool provider using HTTP transport.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/smorand/smoaicli/internal/config"
	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
)

// Provider implements the ToolProvider interface for HTTP MCP servers.
type Provider struct {
	name   string
	url    string
	auth   *config.AuthConfig
	logger *logging.Logger

	client      *http.Client
	tokenSource *OAuth2TokenSource
	tools       []tools.ToolDefinition
	toolsMu     sync.RWMutex
	nextID      atomic.Int64
}

// NewProvider creates a new HTTP MCP provider.
func NewProvider(name, url string, auth *config.AuthConfig, logger *logging.Logger) *Provider {
	return &Provider{
		name:   name,
		url:    url,
		auth:   auth,
		logger: logger.WithComponent("mcp-http-" + name),
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Initialize initializes the HTTP MCP connection.
func (p *Provider) Initialize(ctx context.Context) error {
	// Set up authentication if configured
	if p.auth != nil && p.auth.Type == "oauth2" {
		tokenSource, err := NewOAuth2TokenSource(p.auth, p.logger)
		if err != nil {
			return fmt.Errorf("failed to create OAuth2 token source: %w", err)
		}
		p.tokenSource = tokenSource
	}

	// Initialize MCP connection
	if err := p.initialize(ctx); err != nil {
		return err
	}

	// Get available tools
	if err := p.refreshTools(ctx); err != nil {
		p.logger.Warn().Err(err).Msg("Failed to get tools list")
	}

	p.logger.Info().Str("url", p.url).Msg("MCP HTTP provider initialized")
	return nil
}

// Close closes the HTTP MCP connection.
func (p *Provider) Close(_ context.Context) error {
	p.client.CloseIdleConnections()
	p.logger.Debug().Msg("MCP HTTP provider closed")
	return nil
}

// Tools returns the available tools.
func (p *Provider) Tools(_ context.Context) ([]tools.ToolDefinition, error) {
	p.toolsMu.RLock()
	defer p.toolsMu.RUnlock()

	result := make([]tools.ToolDefinition, len(p.tools))
	copy(result, p.tools)
	return result, nil
}

// Execute executes a tool.
func (p *Provider) Execute(ctx context.Context, toolName string, arguments string) (*tools.ToolResult, error) {
	// Parse arguments
	var args map[string]interface{}
	if arguments != "" {
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return nil, fmt.Errorf("failed to parse arguments: %w", err)
		}
	}

	// Send tool call request
	resp, err := p.call(ctx, "tools/call", map[string]interface{}{
		"name":      toolName,
		"arguments": args,
	})
	if err != nil {
		return nil, err
	}

	if resp.Error != nil {
		return tools.NewErrorResult(fmt.Errorf("MCP error %d: %s", resp.Error.Code, resp.Error.Message)), nil
	}

	// Extract content from result
	content, err := extractContent(resp.Result)
	if err != nil {
		return nil, err
	}

	return tools.NewToolResult(content), nil
}

// RequiresApproval returns true (HTTP tools require approval by default).
func (p *Provider) RequiresApproval() bool {
	return true
}

// initialize sends the MCP initialize message.
func (p *Provider) initialize(ctx context.Context) error {
	resp, err := p.call(ctx, "initialize", map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]interface{}{},
		"clientInfo": map[string]interface{}{
			"name":    "smoaicli",
			"version": "1.0.0",
		},
	})
	if err != nil {
		return err
	}

	if resp.Error != nil {
		return fmt.Errorf("MCP initialize failed: %s", resp.Error.Message)
	}

	return nil
}

// refreshTools fetches the list of available tools.
func (p *Provider) refreshTools(ctx context.Context) error {
	resp, err := p.call(ctx, "tools/list", nil)
	if err != nil {
		return err
	}

	if resp.Error != nil {
		return fmt.Errorf("failed to list tools: %s", resp.Error.Message)
	}

	// Parse tools from result
	resultMap, ok := resp.Result.(map[string]interface{})
	if !ok {
		return fmt.Errorf("unexpected result type")
	}

	toolsList, ok := resultMap["tools"].([]interface{})
	if !ok {
		return fmt.Errorf("tools field not found or invalid")
	}

	p.toolsMu.Lock()
	defer p.toolsMu.Unlock()

	p.tools = make([]tools.ToolDefinition, 0, len(toolsList))
	for _, t := range toolsList {
		toolMap, ok := t.(map[string]interface{})
		if !ok {
			continue
		}

		tool := tools.ToolDefinition{
			Name:        getString(toolMap, "name"),
			Description: getString(toolMap, "description"),
		}

		if params, ok := toolMap["inputSchema"].(map[string]interface{}); ok {
			tool.Parameters = params
		}

		p.tools = append(p.tools, tool)
	}

	p.logger.Debug().Int("count", len(p.tools)).Msg("Refreshed tools list")
	return nil
}

// call sends a JSON-RPC request to the HTTP server.
func (p *Provider) call(ctx context.Context, method string, params interface{}) (*mcpResponse, error) {
	id := p.nextID.Add(1)

	req := mcpRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	jsonBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Add authentication
	if authErr := p.addAuth(ctx, httpReq); authErr != nil {
		return nil, fmt.Errorf("failed to add authentication: %w", authErr)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	var mcpResp mcpResponse
	if err := json.NewDecoder(resp.Body).Decode(&mcpResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &mcpResp, nil
}

// addAuth adds authentication to the HTTP request.
func (p *Provider) addAuth(ctx context.Context, req *http.Request) error {
	if p.auth == nil {
		return nil
	}

	switch p.auth.Type {
	case "oauth2":
		if p.tokenSource != nil {
			token, err := p.tokenSource.Token(ctx)
			if err != nil {
				return err
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+p.auth.BearerToken)
	case "api_key":
		req.Header.Set("X-API-Key", p.auth.APIKey)
	}

	return nil
}

// JSON-RPC types
type mcpRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id,omitempty"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *mcpError   `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// extractContent extracts the text content from an MCP tool result.
func extractContent(result interface{}) (string, error) {
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		return fmt.Sprintf("%v", result), nil
	}

	content, ok := resultMap["content"].([]interface{})
	if !ok {
		return fmt.Sprintf("%v", result), nil
	}

	var text string
	for _, c := range content {
		contentMap, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		if t, ok := contentMap["text"].(string); ok {
			text += t
		}
	}

	return text, nil
}

// getString safely gets a string from a map.
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// Ensure Provider implements tools.ToolProvider.
var _ tools.ToolProvider = (*Provider)(nil)
