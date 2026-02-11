# smoaicli

A local-first AI chat CLI using GGUF models with rich terminal UI, conversation persistence, and extensible tool support.

## Features

- **Local GGUF Model Inference**: Run AI models locally via llama.cpp server
- **Rich Terminal UI**: Bubble Tea based UI with markdown rendering, input history, response stats
- **Conversation Persistence**: Save and resume chat sessions
- **Context Management**: Automatic context compression for long conversations
- **Tool Support**: MCP (local + HTTP) and Go plugin integration
- **Session Stats**: Response time and token count per message, session summary on exit
- **Cross-platform**: Works on macOS, Linux, and Windows

## Installation

### From Source

```bash
git clone https://github.com/smorand/smoaicli.git
cd smoaicli
make build
```

### Requirements

- Go 1.25+
- llama.cpp server (for inference)
- A GGUF model file

## Quick Start

1. Download a GGUF model to `~/.cache/models/`

2. Run smoaicli with the model name:
```bash
./build/smoaicli -m mistral-7b-instruct
```

## Configuration

smoaicli looks for configuration in `~/.local/share/smoaicli/config.yaml` (override with `SMOAICLI_DATA_DIR` env var).

### Default Paths

| Path | Description | Override |
|------|-------------|----------|
| `~/.local/share/smoaicli/config.yaml` | Configuration file | `SMOAICLI_DATA_DIR` |
| `~/.local/share/smoaicli/credentials/` | OAuth tokens | `SMOAICLI_DATA_DIR` |
| `~/.local/share/smoaicli/plugins/` | Go plugins | `SMOAICLI_DATA_DIR` |
| `~/.cache/smoaicli/sessions/` | Session data | `SMOAICLI_CACHE_DIR` |
| `~/.cache/smoaicli/logs/` | Log files (`<session-id>-app.log`, `<session-id>-llama.log`) | `SMOAICLI_CACHE_DIR` |
| `~/.cache/models` | Models cache directory | `models_cache` config |

### Example Configuration

```yaml
# Model cache directory (default: ~/.cache/models)
models_cache: "~/.cache/models"

# Default model from models cache directory
model: "mistral-7b-instruct"

# Context window size
context: 131072

# System prompt file
system_prompt: "AGENT.md"

# Enable tool calling
tools_enabled: true

# Inference backend settings
inference:
  backend: "llamacpp"           # Backend type
  server_path: "llama-server"   # Path to llama-server binary
  host: "127.0.0.1"             # Server host
  port: 8080                    # Server port
  start_timeout: "5m"           # Model loading timeout
  request_timeout: "5m"         # HTTP request timeout (non-streaming)
  batch_size: 512               # Batch size for inference
  threads: 0                    # CPU threads (0 = auto)

# Session settings
session:
  data_dir: "~/.cache/smoaicli/sessions"
  auto_save: true
  max_sessions: 100

# Conversation settings
conversation:
  temperature: 0.7
  top_p: 0.9
  repeat_penalty: 1.1

# Logging (logs stored in ~/.cache/smoaicli/logs/)
logging:
  level: "info"
  dir: "~/.cache/smoaicli/logs/"

# Tools
tools:
  plugin_path: "~/.local/share/smoaicli/plugins"
  auto_approve: []              # Regex patterns for auto-approved tools

  mcp_local:
    - name: "filesystem"
      command: "mcp-server-filesystem"
      args: ["--root", "/home/user"]
      require_approval: false
      timeout: 30s

  mcp_http:
    - name: "remote-tools"
      url: "https://api.example.com/mcp"
      require_approval: true
      oauth2:
        client_id: "${OAUTH_CLIENT_ID}"
        client_secret: "${OAUTH_CLIENT_SECRET}"
        token_url: "https://auth.example.com/token"
        scopes: ["read", "write"]

  plugins:
    - name: "calculator"
      path: "~/.local/smoaicli/plugins/calculator.so"

# Context compression
compression:
  enabled: true
  threshold: 0.9
  keep_recent: 10

# UI preferences
ui:
  theme: "auto"
  markdown_enabled: true
  show_tokens: true
  show_timestamps: true
  max_width: 120
```

## Usage

### Basic Chat

```bash
smoaicli -m model-name
```

### Command Line Options

| Short | Long | Type | Default | Description |
|-------|------|------|---------|-------------|
| `-m` | `--model` | string | from config | Model name in models cache directory |
| `-C` | `--context` | int | 131072 | Context window size in tokens |
| `-r` | `--resume` | string | - | Resume session by ID (YYYYMMDD-HHMMSS-xxxx) |
| `-c` | `--continue` | bool | false | Resume most recent session |
| `-s` | `--system` | string | AGENT.md | System prompt file path |
| `-t` | `--tools` | bool | true | Enable tool calling |
| | `--no-tools` | bool | - | Disable tool calling |
| `-v` | `--verbose` | bool | false | Enable debug logging |

### Examples

```bash
# Chat with a specific model
smoaicli -m granite-4.0-tiny

# Resume the most recent session
smoaicli -m granite-4.0-tiny -c

# Resume a specific session
smoaicli -m granite-4.0-tiny -r 20240115-103000-a1b2

# Use a custom system prompt
smoaicli -m granite-4.0-tiny -s custom-prompt.md

# Disable tools
smoaicli -m granite-4.0-tiny --no-tools

# Debug mode
smoaicli -m granite-4.0-tiny -v
```

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Send message |
| `Shift+Enter` | New line |
| `Up/Down` | Navigate input history |
| `Ctrl+Y` | Copy last assistant response |
| `Esc` | Clear input |
| `Ctrl+C` | Quit |
| `Ctrl+D` | Quit |

## Development

### Build

```bash
make build
```

### Test

```bash
make test
```

### Lint

```bash
make lint
```

### Cross-platform Build

```bash
make build-all
```

## Architecture

```
smoaicli/
├── cmd/           # CLI commands (Cobra)
├── internal/
│   ├── app/       # Application orchestration
│   ├── config/    # Configuration (Viper)
│   ├── inference/ # AI model backends
│   ├── session/   # Session persistence
│   ├── conversation/ # Message history
│   ├── compression/  # Context compression
│   ├── tools/     # Tool system
│   └── ui/        # Terminal UI (Bubble Tea)
├── pkg/plugin/    # Plugin SDK
└── test/          # E2E tests
```

## License

MIT
