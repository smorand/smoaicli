//go:build !windows

// Package plugin provides Go plugin loading for tool providers.
package plugin

import (
	"context"
	"fmt"
	"plugin"

	"github.com/rs/zerolog"
	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
	pluginSDK "github.com/smorand/smoaicli/pkg/plugin"
)

// Provider wraps a Go plugin as a ToolProvider.
type Provider struct {
	name             string
	path             string
	logger           *logging.Logger
	plugin           *plugin.Plugin
	impl             pluginSDK.Provider
	requiresApproval bool // From config, overrides plugin default
}

// LoadProvider loads a Go plugin and returns a ToolProvider.
// The requiresApproval parameter overrides the plugin's default RequiresApproval setting.
func LoadProvider(name, path string, requiresApproval bool, logger *logging.Logger) (*Provider, error) {
	logger = logger.WithComponent("plugin-" + name)

	p, err := plugin.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open plugin: %w", err)
	}

	// Look for NewProvider function
	sym, err := p.Lookup("NewProvider")
	if err != nil {
		return nil, fmt.Errorf("plugin does not export NewProvider: %w", err)
	}

	// Type assert to expected function signature (using SDK types)
	newProviderFn, ok := sym.(func(pluginSDK.Logger) pluginSDK.Provider)
	if !ok {
		return nil, fmt.Errorf("NewProvider has wrong signature, expected func(plugin.Logger) plugin.Provider")
	}

	// Create a logger adapter that implements plugin.Logger
	loggerAdapter := &loggerAdapter{logger: logger}
	impl := newProviderFn(loggerAdapter)

	return &Provider{
		name:             name,
		path:             path,
		logger:           logger,
		plugin:           p,
		impl:             impl,
		requiresApproval: requiresApproval,
	}, nil
}

// loggerAdapter adapts logging.Logger to plugin.Logger interface.
type loggerAdapter struct {
	logger *logging.Logger
}

func (a *loggerAdapter) Debug() pluginSDK.LogEvent {
	event := a.logger.Debug()
	return &logEventAdapter{event: event}
}

func (a *loggerAdapter) Info() pluginSDK.LogEvent {
	event := a.logger.Info()
	return &logEventAdapter{event: event}
}

func (a *loggerAdapter) Warn() pluginSDK.LogEvent {
	event := a.logger.Warn()
	return &logEventAdapter{event: event}
}

func (a *loggerAdapter) Error() pluginSDK.LogEvent {
	event := a.logger.Error()
	return &logEventAdapter{event: event}
}

// logEventAdapter adapts zerolog events to plugin.LogEvent interface.
type logEventAdapter struct {
	event *zerolog.Event
}

func (e *logEventAdapter) Str(key, val string) pluginSDK.LogEvent {
	e.event = e.event.Str(key, val)
	return e
}

func (e *logEventAdapter) Int(key string, val int) pluginSDK.LogEvent {
	e.event = e.event.Int(key, val)
	return e
}

func (e *logEventAdapter) Err(err error) pluginSDK.LogEvent {
	e.event = e.event.Err(err)
	return e
}

func (e *logEventAdapter) Msg(msg string) {
	e.event.Msg(msg)
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Initialize initializes the plugin provider.
func (p *Provider) Initialize(ctx context.Context) error {
	return p.impl.Initialize(ctx)
}

// Close closes the plugin provider.
func (p *Provider) Close(ctx context.Context) error {
	return p.impl.Close(ctx)
}

// Tools returns the available tools.
func (p *Provider) Tools(ctx context.Context) ([]tools.ToolDefinition, error) {
	sdkTools, err := p.impl.Tools(ctx)
	if err != nil {
		return nil, err
	}

	// Convert plugin.ToolDefinition to tools.ToolDefinition
	result := make([]tools.ToolDefinition, len(sdkTools))
	for i, t := range sdkTools {
		result[i] = tools.ToolDefinition{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.Parameters,
		}
	}
	return result, nil
}

// Execute executes a tool.
func (p *Provider) Execute(ctx context.Context, toolName string, arguments string) (*tools.ToolResult, error) {
	sdkResult, err := p.impl.Execute(ctx, toolName, arguments)
	if err != nil {
		return nil, err
	}

	// Convert plugin.ToolResult to tools.ToolResult
	return &tools.ToolResult{
		Content:  sdkResult.Content,
		IsError:  sdkResult.IsError,
		Metadata: sdkResult.Metadata,
	}, nil
}

// RequiresApproval returns whether this provider requires approval.
// This uses the config value passed to LoadProvider, not the plugin's default.
func (p *Provider) RequiresApproval() bool {
	return p.requiresApproval
}

// Ensure Provider implements tools.ToolProvider.
var _ tools.ToolProvider = (*Provider)(nil)
