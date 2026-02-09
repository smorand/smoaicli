package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	cfg, err := Load()
	require.NoError(t, err)
	assert.NotNil(t, cfg)

	// Verify defaults
	assert.Equal(t, 131072, cfg.Model.ContextSize)
	assert.Equal(t, -1, cfg.Model.GPULayers)
	assert.Equal(t, "llamacpp", cfg.Inference.Backend)
	assert.Equal(t, "127.0.0.1", cfg.Inference.Host)
	assert.Equal(t, 8080, cfg.Inference.Port)
	assert.True(t, cfg.Tools.Enabled)
	assert.True(t, cfg.UI.MarkdownEnabled)
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name:    "valid config",
			cfg:     &Config{},
			wantErr: false,
		},
		{
			name: "invalid port",
			cfg: &Config{
				Inference: InferenceConfig{Port: -1},
			},
			wantErr: true,
		},
		{
			name: "invalid context size",
			cfg: &Config{
				Model: ModelConfig{ContextSize: -100},
			},
			wantErr: true,
		},
		{
			name: "invalid temperature",
			cfg: &Config{
				Conversation: ConversationConfig{Temperature: 5.0},
			},
			wantErr: true,
		},
		{
			name: "invalid compression threshold",
			cfg: &Config{
				Conversation: ConversationConfig{CompressionThreshold: 1.5},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.cfg)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
