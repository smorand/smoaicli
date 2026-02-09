//go:build windows

// Package plugin provides Go plugin loading for tool providers.
// Windows does not support Go plugins, so this is a stub implementation.
package plugin

import (
	"context"
	"fmt"

	"github.com/smorand/smoaicli/internal/logging"
	"github.com/smorand/smoaicli/internal/tools"
)

// Provider is a stub on Windows.
type Provider struct {
	name string
}

// LoadProvider returns an error on Windows.
func LoadProvider(name, _ string, _ bool, _ *logging.Logger) (*Provider, error) {
	return nil, fmt.Errorf("Go plugins are not supported on Windows")
}

// Name returns the provider name.
func (p *Provider) Name() string {
	return p.name
}

// Initialize returns an error on Windows.
func (p *Provider) Initialize(_ context.Context) error {
	return fmt.Errorf("Go plugins are not supported on Windows")
}

// Close does nothing on Windows.
func (p *Provider) Close(_ context.Context) error {
	return nil
}

// Tools returns an error on Windows.
func (p *Provider) Tools(_ context.Context) ([]tools.ToolDefinition, error) {
	return nil, fmt.Errorf("Go plugins are not supported on Windows")
}

// Execute returns an error on Windows.
func (p *Provider) Execute(_ context.Context, _ string, _ string) (*tools.ToolResult, error) {
	return nil, fmt.Errorf("Go plugins are not supported on Windows")
}

// RequiresApproval returns true.
func (p *Provider) RequiresApproval() bool {
	return true
}

// Ensure Provider implements tools.ToolProvider.
var _ tools.ToolProvider = (*Provider)(nil)
