# smoaicli - AI Agent Documentation

## Project Overview

**smoaicli** is a local-first AI chat CLI using GGUF models with rich terminal UI, conversation persistence, and extensible tool support.

**Tech Stack:**
- Go 1.25+
- Cobra/Viper (CLI/Config)
- Bubble Tea/Lip Gloss/Glamour (Terminal UI)
- zerolog (Logging)
- llama.cpp (Inference backend)

## Key Commands

```bash
# Build
make build

# Build plugins
make plugins

# Install plugins to ~/.local/smoaicli/plugins/
make install-plugins

# Test
make test

# Lint
make lint

# E2E tests
make e2e

# All checks
make verify

# Cross-platform build
make build-all
```

## CLI Usage

```bash
# Basic usage
smoaicli -m model-name

# With options
smoaicli -m granite-4.0-tiny -C 4096 -v

# Resume session
smoaicli -m model-name -c         # Most recent
smoaicli -m model-name -r 20240115-103000-a1b2  # Specific
```

### Flags
| Short | Long | Description |
|-------|------|-------------|
| `-m` | `--model` | Model name in ~/.cache/models |
| `-C` | `--context` | Context window size (default: 131072) |
| `-r` | `--resume` | Resume session by datetime |
| `-c` | `--continue` | Resume most recent session |
| `-s` | `--system` | System prompt file (default: AGENT.md) |
| `-t` | `--tools` | Enable tools (default: true) |
| | `--no-tools` | Disable tools |
| `-v` | `--verbose` | Debug logging |

### In-App Commands

| Command | Description |
|---------|-------------|
| `/clear` | Clear the screen |
| `/copy` | Copy last assistant response to clipboard |
| `/copy all` | Copy entire conversation to clipboard |
| `/mcp:add <name> <cmd> [args]` | Add local MCP server |
| `/mcp:del <name>` | Remove MCP server |
| `/mcp:list` | List configured MCPs |
| `/plugin:add <name> <path>` | Add Go plugin |
| `/plugin:del <name>` | Remove plugin |
| `/plugin:list` | List plugins |
| `/tools:list` | List all available tools by provider |
| `/model <name>` | Change model and reload |
| `/conf:write` | Save config to ~/.smoaicli/config.yaml |
| `/conf:reload` | Reload config from file |
| `/help` | Show command help |
| `/quit`, `/exit` | Exit application |

### Keyboard Shortcuts

| Shortcut | Description |
|----------|-------------|
| `Enter` | Send message |
| `Shift+Enter` | New line in input |
| `Up/Down` | Navigate input history |
| `Ctrl+Y` | Copy last assistant response |
| `Ctrl+C` | Quit |
| `Esc` | Clear input |

### UI Features

- **Model Loading State**: Shows "Model Loading..." during startup, blocks input until ready
- **Load Duration**: Displays time taken to load model after startup
- **Response Stats**: Shows response time and token count below each assistant message
- **Session Summary**: Displays total tokens and response time stats (min/max/avg) on exit
- **Input History**: Navigate previous inputs with Up/Down arrows
- **Title Bar**: Shows model name and context window size

## Project Structure

```
smoaicli/
├── cmd/
│   └── smoaicli/main.go   # Entry point (minimal)
├── internal/
│   ├── app/               # Application orchestration
│   ├── cli/               # CLI command definitions (Cobra)
│   ├── commands/          # In-app command handler (/commands)
│   ├── config/            # Viper configuration
│   ├── inference/         # Backend interface + llama.cpp
│   ├── session/           # Session persistence (JSON)
│   ├── conversation/      # Message history
│   ├── compression/       # Context compression
│   ├── tools/             # Tool registry + MCP + plugins
│   │   ├── mcp/local/     # MCP stdio transport
│   │   ├── mcp/http/      # MCP HTTP + OAuth2
│   │   └── plugin/        # Go plugin loader
│   ├── ui/                # UI interfaces
│   │   └── terminal/      # Bubble Tea implementation
│   └── logging/           # zerolog wrapper
├── pkg/plugin/            # Plugin SDK contract
├── plugins/
│   └── standard/          # Standard tools plugin
└── test/e2e/              # E2E test specs
```

## Configuration

Config file: `.smoaicli/config.yaml` in current directory

### Default Paths

| Path | Description |
|------|-------------|
| `~/.local/share/smoaicli/config.yaml` | Configuration file (override: `SMOAICLI_DATA_DIR`) |
| `~/.local/share/smoaicli/credentials/` | OAuth tokens (override: `SMOAICLI_DATA_DIR`) |
| `~/.local/share/smoaicli/plugins/` | Plugins path (override: `SMOAICLI_DATA_DIR`) |
| `~/.cache/smoaicli/sessions/` | Session data directory (override: `SMOAICLI_CACHE_DIR`) |
| `~/.cache/smoaicli/logs/` | Log files directory (override: `SMOAICLI_CACHE_DIR`) |
| `~/.cache/models` | Models cache directory |

### Log Files

Session-oriented logging with format `<session-id>-<type>.log`:
- `YYYYMMDD-HHMMSS-<uid>-app.log` - Application logs
- `YYYYMMDD-HHMMSS-<uid>-llama.log` - llama.cpp server logs

### Key Configuration Options

| Setting | Default | Description |
|---------|---------|-------------|
| `inference.start_timeout` | `5m` | Model loading timeout |
| `inference.request_timeout` | `5m` | HTTP request timeout (non-streaming only) |
| `inference.server_path` | `llama-server` | Path to llama-server binary |
| `inference.port` | `8080` | Server port |
| `session.data_dir` | `~/.cache/smoaicli/sessions/` | Session storage |
| `logging.dir` | `~/.cache/smoaicli/logs/` | Log directory |
| `conversation.temperature` | `0.7` | Generation temperature |
| `tools.plugin_path` | `~/.local/share/smoaicli/plugins/` | Plugins directory |

### Standard Plugin Tools

The `standard` plugin provides these tools:

| Tool | Description |
|------|-------------|
| `execute` | Execute a program on the local system |
| `file_size` | Get file size in bytes |
| `file_line_count` | Count lines in a file |
| `file_read` | Read file contents (with optional line range) |
| `file_write` | Write/replace file content |
| `file_append` | Append content to a file |
| `file_patch` | Apply a unified diff patch |
| `file_delete` | Delete a file |
| `dir_list` | List directory contents |
| `dir_make` | Create a directory |
| `dir_remove` | Remove a directory |
| `current_datetime` | Get current date/time |
| `get_cwd` | Get current working directory |

## Essential Conventions

### Naming
- Packages: lowercase single words
- Files: snake_case
- Types: PascalCase
- Functions: PascalCase (exported), camelCase (private)

### Error Handling
- Always wrap errors with context: `fmt.Errorf("operation failed: %w", err)`
- Use custom error types for domain errors

### Testing
- Unit tests: `*_test.go` in same package
- E2E tests: `test/e2e/` with `//go:build e2e` tag

## Documentation Index

- `.agent_docs/architecture.md` - Detailed architecture decisions
- `.agent_docs/golang.md` - Go coding standards and conventions
- `.agent_docs/makefile.md` - Makefile usage and targets
- `.agent_docs/testing.md` - Test strategy and specifications
- `.agent_docs/tools.md` - Tool system and MCP integration
