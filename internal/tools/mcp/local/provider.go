// Package local provides an MCP tool provider using local stdio processes.
package local

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"

	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
)

// Provider implements the ToolProvider interface for local MCP servers.
type Provider struct {
	name    string
	command string
	args    []string
	env     []string
	logger  *logging.Logger

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	mu     sync.Mutex

	tools       []tools.ToolDefinition
	toolsMu     sync.RWMutex
	nextID      atomic.Int64
	responses   map[int64]chan *mcpResponse
	responsesMu sync.Mutex
}

// NewProvider creates a new local MCP provider.
func NewProvider(name, command string, args, env []string, logger *logging.Logger) *Provider {
	return &Provider{
		name:      name,
		command:   command,
		args:      args,
		env:       env,
		logger:    logger.WithComponent("mcp-local-" + name),
		responses: make(map[int64]chan *mcpResponse),
	}
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Initialize starts the MCP server process.
func (p *Provider) Initialize(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.cmd = exec.CommandContext(ctx, p.command, p.args...)
	p.cmd.Env = append(os.Environ(), p.env...)

	// Set up pipes
	var err error
	p.stdin, err = p.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	stdout, err := p.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %w", err)
	}
	p.stdout = bufio.NewReader(stdout)

	// Start the process
	if err := p.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start MCP server: %w", err)
	}

	// Start reading responses
	go p.readResponses()

	// Initialize MCP connection
	if err := p.initialize(ctx); err != nil {
		_ = p.Close(ctx)
		return err
	}

	// Get available tools
	if err := p.refreshTools(ctx); err != nil {
		p.logger.Warn().Err(err).Msg("Failed to get tools list")
	}

	p.logger.Info().Str("command", p.command).Msg("MCP server started")
	return nil
}

// Close stops the MCP server process.
func (p *Provider) Close(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stdin != nil {
		_ = p.stdin.Close()
	}

	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Signal(os.Interrupt)
		done := make(chan error, 1)
		go func() {
			done <- p.cmd.Wait()
		}()

		select {
		case <-ctx.Done():
			_ = p.cmd.Process.Kill()
		case <-done:
		}
	}

	p.logger.Debug().Msg("MCP server stopped")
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

// RequiresApproval returns true (local tools require approval by default).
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

	// Send initialized notification
	return p.notify("notifications/initialized", nil)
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

// call sends a JSON-RPC request and waits for the response.
func (p *Provider) call(ctx context.Context, method string, params interface{}) (*mcpResponse, error) {
	id := p.nextID.Add(1)

	req := mcpRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	// Create response channel
	respChan := make(chan *mcpResponse, 1)
	p.responsesMu.Lock()
	p.responses[id] = respChan
	p.responsesMu.Unlock()

	defer func() {
		p.responsesMu.Lock()
		delete(p.responses, id)
		p.responsesMu.Unlock()
	}()

	// Send request
	if err := p.send(req); err != nil {
		return nil, err
	}

	// Wait for response
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case resp := <-respChan:
		return resp, nil
	}
}

// notify sends a JSON-RPC notification (no response expected).
func (p *Provider) notify(method string, params interface{}) error {
	req := mcpRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	}
	return p.send(req)
}

// send writes a JSON-RPC message to the server.
func (p *Provider) send(req mcpRequest) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	data, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	data = append(data, '\n')
	if _, err := p.stdin.Write(data); err != nil {
		return fmt.Errorf("failed to write request: %w", err)
	}

	return nil
}

// readResponses reads JSON-RPC responses from the server.
func (p *Provider) readResponses() {
	for {
		line, err := p.stdout.ReadBytes('\n')
		if err != nil {
			if err != io.EOF {
				p.logger.Error().Err(err).Msg("Error reading from MCP server")
			}
			return
		}

		var resp mcpResponse
		if err := json.Unmarshal(line, &resp); err != nil {
			p.logger.Warn().Err(err).Msg("Failed to parse MCP response")
			continue
		}

		// Route response to waiting caller
		p.responsesMu.Lock()
		if ch, ok := p.responses[resp.ID]; ok {
			ch <- &resp
		}
		p.responsesMu.Unlock()
	}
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
