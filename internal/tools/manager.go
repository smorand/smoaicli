package tools

import (
	"context"
	"fmt"
	"sync"

	"github.com/smorand/smoaicli/internal/config"
	"github.com/smorand/smoaicli/internal/logging"
)

// Manager manages tool providers and tool execution.
type Manager struct {
	logger    *logging.Logger
	providers []ToolProvider
	toolMap   map[string]ToolProvider
	approval  *ApprovalState
	mu        sync.RWMutex
}

// NewManager creates a new tool manager.
func NewManager(logger *logging.Logger) *Manager {
	return &Manager{
		logger:    logger.WithComponent("tools-manager"),
		providers: make([]ToolProvider, 0),
		toolMap:   make(map[string]ToolProvider),
		approval:  NewApprovalState(),
	}
}

// RegisterProvider adds and initializes a provider.
func (m *Manager) RegisterProvider(ctx context.Context, provider ToolProvider) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := provider.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize provider %s: %w", provider.Name(), err)
	}

	// Get tools from provider
	tools, err := provider.Tools(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tools from provider %s: %w", provider.Name(), err)
	}

	// Register tools
	for _, tool := range tools {
		m.toolMap[tool.Name] = provider
	}

	m.providers = append(m.providers, provider)
	m.logger.Debug().Str("provider", provider.Name()).Int("tools", len(tools)).Msg("Added provider")
	return nil
}

// Initialize initializes all configured tool providers.
// This is called by the application to set up providers from config.
// The actual provider creation is done by the app layer to avoid import cycles.
func (m *Manager) Initialize(_ context.Context, _ *config.Config) error {
	// Provider registration is done externally to avoid import cycles
	// The app.go creates the providers and calls RegisterProvider
	m.logger.Info().Int("providers", len(m.providers)).Int("tools", len(m.toolMap)).Msg("Tool manager initialized")
	return nil
}

// Close closes all providers.
func (m *Manager) Close(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for _, provider := range m.providers {
		if err := provider.Close(ctx); err != nil {
			m.logger.Warn().Err(err).Str("provider", provider.Name()).Msg("Failed to close provider")
			lastErr = err
		}
	}

	m.providers = nil
	m.toolMap = nil

	return lastErr
}

// Tools returns all available tool definitions.
func (m *Manager) Tools(_ context.Context) ([]ToolDefinition, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var tools []ToolDefinition
	for _, provider := range m.providers {
		providerTools, err := provider.Tools(context.Background())
		if err != nil {
			m.logger.Warn().Err(err).Str("provider", provider.Name()).Msg("Failed to get tools")
			continue
		}
		tools = append(tools, providerTools...)
	}

	return tools, nil
}

// Execute executes a tool by name.
func (m *Manager) Execute(ctx context.Context, toolName string, arguments string) (*ToolResult, error) {
	m.mu.RLock()
	provider, exists := m.toolMap[toolName]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("unknown tool: %s", toolName)
	}

	m.logger.Debug().Str("tool", toolName).Msg("Executing tool")

	result, err := provider.Execute(ctx, toolName, arguments)
	if err != nil {
		return nil, fmt.Errorf("tool execution failed: %w", err)
	}

	return result, nil
}

// AutoApprove adds a tool or pattern to the auto-approve list.
func (m *Manager) AutoApprove(toolOrPattern string) {
	if err := m.approval.AutoApprove(toolOrPattern); err != nil {
		m.logger.Warn().Err(err).Str("pattern", toolOrPattern).Msg("Failed to add auto-approve pattern")
	}
}

// RequiresApproval checks if a tool requires user approval.
func (m *Manager) RequiresApproval(toolName string) bool {
	if m.approval.IsApproved(toolName) {
		return false
	}

	m.mu.RLock()
	provider, exists := m.toolMap[toolName]
	m.mu.RUnlock()

	if !exists {
		return true
	}

	return provider.RequiresApproval()
}

// ToolCount returns the number of registered tools.
func (m *Manager) ToolCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.toolMap)
}

// ProviderCount returns the number of registered providers.
func (m *Manager) ProviderCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.providers)
}

// ProviderInfo holds information about a provider and its tools.
type ProviderInfo struct {
	Name  string
	Tools []ToolDefinition
}

// GetProviders returns information about all registered providers and their tools.
func (m *Manager) GetProviders(ctx context.Context) []ProviderInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]ProviderInfo, 0, len(m.providers))
	for _, provider := range m.providers {
		tools, err := provider.Tools(ctx)
		if err != nil {
			m.logger.Warn().Err(err).Str("provider", provider.Name()).Msg("Failed to get tools for listing")
			continue
		}
		result = append(result, ProviderInfo{
			Name:  provider.Name(),
			Tools: tools,
		})
	}
	return result
}
