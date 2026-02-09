# smoaicli - Specifications

> **Version**: 1.2.0
> **Last Updated**: 2026-02-02
> **Status**: Draft
> **Owner**: Sebastien MORAND

---

## 1. Overview

**Summary**: A local-first AI chat CLI using safetensors models with rich terminal UI, conversation persistence, and extensible tool support.

**Purpose**: Provide a Claude Code / Gemini CLI-like conversational experience that runs entirely locally with no cloud dependencies, supporting MCP tools and native Go plugins for extensibility.

---

## 2. Problem Statement

### Current Pain Points

1. **Privacy concerns**: Cloud-based AI assistants require sending data to external servers
2. **Offline unavailability**: Existing CLIs (Claude Code, Gemini CLI) require internet connectivity
3. **Cost**: API-based solutions incur per-token costs for heavy users
4. **Limited extensibility**: Existing solutions have rigid tool integration patterns

### Target Users

| User Type | Description | Primary Needs |
|-----------|-------------|---------------|
| Developers | Technical users comfortable with CLI | Local inference, tool integration, session management |
| Privacy-conscious users | Users wanting AI without cloud | 100% local operation, no data leakage |
| Power users | Heavy AI users | Cost-free unlimited usage, customization |

**Note**: Architecture supports future Web UI frontend for broader user reach.

### Impact of Not Solving

- Users must choose between privacy and AI assistance
- No offline-capable rich AI chat experience exists for CLI users
- Tool integration remains fragmented across different AI CLIs

---

## 3. Goals & Non-Goals

### Goals (In Scope)

1. **Local-only inference**: Run models from configurable cache directory using GGUF format
2. **Rich terminal UI**: Markdown rendering, syntax highlighting, abstracted for future Web UI
3. **Session management**: Auto-save conversations, resume capability
4. **Tool extensibility**: Support MCP (local + HTTP with OAuth2) and native Go plugins
5. **Context management**: Automatic compression when approaching context limits
6. **Cross-platform**: macOS, Linux, and Windows compatible
7. **Human-in-the-loop**: Optional tool approval before execution
8. **Cost tracking**: Token counting per message for usage analysis

### Non-Goals (Out of Scope)

1. **Code generation/IDE features**: This is a communication tool, not a dev assistant
2. **Cloud/API model support**: No OpenAI, Anthropic, or other cloud APIs
3. **Model training/fine-tuning**: Only inference
4. **GUI application**: CLI only (Web UI is future consideration)
5. **Image/multimodal support**: Not in v1.0 (can be added via MCP tools)
6. **Accessibility (WCAG)**: Not applicable for CLI application

### Future Considerations

- Web UI mode (serve locally) - architecture prepared with UI abstraction
- A2A (Agent-to-Agent) compatibility mode
- Model downloading/management
- Multi-model conversations (routing)
- Voice input/output

---

## 4. Functional Requirements

### 4.1 CLI Interface

#### FR-001: Command-line Arguments

- **Description**: Parse and validate command-line arguments with priority: CLI > config > defaults
- **Priority**: Must Have
- **Arguments**:

| Flag | Long | Type | Default | Description |
|------|------|------|---------|-------------|
| `-m` | `--model` | string | from config | Model name in models cache directory |
| `-C` | `--context` | int | 131072 (128k) | Context window size in tokens |
| `-r` | `--resume` | string | - | Resume session by datetime (format: `YYYY-MM-DD_HH-MM-SS`) |
| `-c` | `--continue` | bool | false | Resume most recent session |
| `-s` | `--system` | string | `AGENT.md` | System prompt file path |
| `-t` | `--tools` | bool | from config | Enable tool calling |
| `--no-tools` | - | bool | - | Disable tool calling |
| `-v` | `--verbose` | bool | false | Enable debug logging |

- **Acceptance Criteria**:
  - [ ] All flags parsed correctly
  - [ ] Help text documents each flag
  - [ ] Error on conflicting flags (`-r` and `-c`)
  - [ ] Model flag mandatory if no config exists and no default configured

#### FR-002: Configuration File

- **Description**: Load configuration from `.smoaicli/config.yaml` in current directory
- **Priority**: Must Have
- **Config Schema**:

```yaml
# Model cache directory (default: ~/.cache/models)
models_cache: "~/.cache/models"

# Default model from models cache directory
model: "mistral-7b-instruct"

# Context window size
context: 131072

# System prompt file (relative to CWD or absolute)
system_prompt: "AGENT.md"

# Enable tool calling
tools_enabled: true

# Logging configuration
logging:
  level: "info"  # debug, info, warn, error
  file: ".smoaicli/logs/smoaicli.log"

# Tool definitions
tools:
  mcp_local:
    - name: "filesystem"
      command: "mcp-server-filesystem"
      args: ["--root", "/home/user"]
      require_approval: false  # Default: false
      timeout: 30s

  mcp_http:
    - name: "weather"
      url: "http://localhost:8080/mcp"
      require_approval: true   # Require user approval before execution
      timeout: 60s
      retry:
        max_attempts: 3
        backoff: "exponential"  # exponential or linear
        initial_delay: 1s
      # Static headers for API keys
      headers:
        X-API-Key: "${WEATHER_API_KEY}"

    - name: "enterprise-api"
      url: "https://api.example.com/mcp"
      require_approval: true
      timeout: 120s
      retry:
        max_attempts: 3
        backoff: "exponential"
        initial_delay: 1s
      # OAuth2 authentication
      oauth2:
        client_id: "${OAUTH_CLIENT_ID}"
        client_secret: "${OAUTH_CLIENT_SECRET}"
        token_url: "https://auth.example.com/oauth2/token"
        scopes: ["read", "write"]
        # Tokens stored in .smoaicli/credentials/{tool_name}_token.json

  plugins:
    - name: "calculator"
      path: "~/.smoaicli/plugins/calculator.so"
      require_approval: false

# Context compression
compression:
  enabled: true
  threshold: 0.9  # Trigger at 90% capacity
  keep_recent: 10  # Keep last N messages intact

# UI preferences
ui:
  theme: "auto"  # auto, dark, light
  show_tokens: true
  show_time: true
```

- **Acceptance Criteria**:
  - [ ] YAML parsed without error
  - [ ] Missing file is not an error (use defaults)
  - [ ] Invalid YAML reports clear error with line number
  - [ ] Environment variable expansion in values
  - [ ] `models_cache` path expanded and validated

#### FR-003: Startup Validation

- **Description**: Validate environment before starting conversation
- **Priority**: Must Have
- **Checks**:
  1. llama.cpp server binary available in PATH or configured path
  2. Model file exists in cache directory
  3. System prompt file readable (if specified)
  4. Config file valid (if exists)
- **Acceptance Criteria**:
  - [ ] Clear, user-friendly error messages for each failure
  - [ ] Suggests installation steps if llama.cpp missing
  - [ ] Lists available models if specified model not found
  - [ ] Exit code 1 on validation failure

### 4.2 Model Inference

#### FR-004: Model Loading

- **Description**: Load and initialize GGUF models from configurable cache directory
- **Priority**: Must Have
- **Default Cache**: `~/.cache/models` (configurable via `models_cache` in config)
- **Acceptance Criteria**:
  - [ ] Discovers models in `{models_cache}/{model_name}/`
  - [ ] Supports GGUF format
  - [ ] Reports clear error if model not found
  - [ ] Shows loading progress indicator
  - [ ] Validates model architecture compatibility

#### FR-005: Inference Backend

- **Description**: Abstract inference behind a backend interface for flexibility
- **Priority**: Must Have
- **Supported Backends**:
  1. **llama.cpp server** (default): Start llama-server subprocess, communicate via HTTP
  2. **External server**: Connect to existing llama.cpp/Ollama server via URL
- **Acceptance Criteria**:
  - [ ] Backend interface defined for swappability
  - [ ] llama-server started automatically if not running
  - [ ] GPU/Metal acceleration detected and used on macOS
  - [ ] CUDA acceleration on Windows/Linux
  - [ ] Clean shutdown of subprocess on exit

#### FR-006: Streaming Generation

- **Description**: Stream tokens as they are generated
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] First token appears within 500ms of request
  - [ ] Tokens render immediately as received
  - [ ] Ctrl+C interrupts generation cleanly
  - [ ] Partial response preserved in history on interrupt

### 4.3 Conversation Management

#### FR-007: System Prompt Injection

- **Description**: Inject system prompt with dynamic metadata at conversation start
- **Priority**: Must Have
- **System Prompt Format**:

```
CURRENT DATETIME: 2026-02-02T14:30:45+01:00
MESSAGE COUNT: 0

[Contents of AGENT.md or specified system file]
```

- **Acceptance Criteria**:
  - [ ] Datetime in ISO 8601 format with timezone
  - [ ] Message count updated each turn
  - [ ] System file loaded from CWD or config path
  - [ ] Error if system file not found (unless default missing)

#### FR-008: Session Auto-Save

- **Description**: Automatically persist conversations to disk with token metrics
- **Priority**: Must Have
- **Storage Format**: JSON in `.smoaicli/sessions/`
- **File Naming**: `{YYYY-MM-DD}_{HH-MM-SS}_{model_name}.json`
- **Schema**:

```json
{
  "id": "2026-02-02_14-30-45",
  "model": "mistral-7b-instruct",
  "context_size": 131072,
  "system_prompt_file": "AGENT.md",
  "created_at": "2026-02-02T14:30:45+01:00",
  "updated_at": "2026-02-02T15:45:12+01:00",
  "message_count": 24,
  "total_tokens_in": 15420,
  "total_tokens_out": 8930,
  "messages": [
    {
      "role": "system",
      "content": "CURRENT DATETIME: ...",
      "timestamp": "2026-02-02T14:30:45+01:00",
      "tokens": 245
    },
    {
      "role": "user",
      "content": "Hello!",
      "timestamp": "2026-02-02T14:30:46+01:00",
      "tokens_in": 5,
      "attachments": []
    },
    {
      "role": "assistant",
      "content": "Hi there! How can I help?",
      "timestamp": "2026-02-02T14:30:48+01:00",
      "tokens_out": 12,
      "tool_calls": []
    },
    {
      "role": "tool",
      "content": "{\"result\": 42}",
      "tool_call_id": "call_abc123",
      "timestamp": "2026-02-02T14:31:00+01:00",
      "tokens_in": 8
    }
  ],
  "compression_history": []
}
```

- **Acceptance Criteria**:
  - [ ] Saved after each complete exchange
  - [ ] Atomic write (temp file + rename)
  - [ ] Directory created if missing
  - [ ] File permissions 600 (user only)
  - [ ] Token counts accurate per message
  - [ ] Running totals maintained

#### FR-009: Session Resume

- **Description**: Restore previous conversation state
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] `-r DATETIME` loads exact session
  - [ ] `-c` loads most recent session
  - [ ] Context restored including compressed history
  - [ ] Message counter continues from saved value
  - [ ] Token counters continue from saved values
  - [ ] System prompt re-injected with current datetime

### 4.4 Context Management

#### FR-010: Context Window Tracking

- **Description**: Monitor token usage against context limit
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] Token count displayed in status bar
  - [ ] Warning at 80% capacity
  - [ ] Compression triggered at 90% capacity

#### FR-011: Context Compression

- **Description**: Summarize older messages when approaching context limit
- **Priority**: Must Have
- **Strategy**:
  1. Keep last N messages (configurable, default 10) intact
  2. Summarize older messages using the model itself (model-agnostic prompt)
  3. Store compression event in session history
  4. Summary becomes new "early context" block
- **Acceptance Criteria**:
  - [ ] Recent messages preserved verbatim
  - [ ] Summary captures key information from older messages
  - [ ] Compression logged in session file
  - [ ] User notified when compression occurs
  - [ ] Can disable compression (truncate instead) via config

### 4.5 Tool System

#### FR-012: Multi-Turn Tool Execution (Agentic Loop)

- **Description**: Support iterative tool calling where model can call tools and continue reasoning
- **Priority**: Must Have
- **Flow**:
  1. Model generates response
  2. If response contains tool call(s):
     a. Check `require_approval` flag for each tool
     b. If approval required, prompt user: `[Allow {tool_name}({args})?] (y/n/always)`
     c. Execute approved tools
     d. Send tool results back to model
     e. Model continues generating (may call more tools)
  3. Loop until model generates final response without tool calls
- **Acceptance Criteria**:
  - [ ] Detects tool call requests in model output
  - [ ] Executes tools and injects results
  - [ ] Supports multiple tool calls per turn
  - [ ] Model can reason about tool results
  - [ ] Loop terminates on final response or max iterations

#### FR-013: Tool Approval (Human-in-the-Loop)

- **Description**: Optional user approval before tool execution
- **Priority**: Must Have
- **Configuration**: Per-tool `require_approval` flag (default: `false`)
- **Approval Prompt**:
```
[Tool: calculator.evaluate]
Arguments: {"expression": "2+2"}
Allow execution? (y)es / (n)o / (a)lways for this session:
```
- **Acceptance Criteria**:
  - [ ] `require_approval: true` prompts user before each call
  - [ ] `require_approval: false` (default) executes immediately
  - [ ] "always" option auto-approves tool for rest of session
  - [ ] "no" returns error message to model
  - [ ] Approval state not persisted across sessions

#### FR-014: MCP Local Tool Support

- **Description**: Load and execute MCP tools from local processes
- **Priority**: Should Have
- **Acceptance Criteria**:
  - [ ] Spawns MCP server subprocess
  - [ ] Communicates via stdin/stdout JSON-RPC
  - [ ] Tool schemas exposed to model
  - [ ] Tool results injected into conversation
  - [ ] `require_approval` respected

#### FR-015: MCP HTTP Tool Support

- **Description**: Connect to remote MCP servers via HTTP with authentication and resilience
- **Priority**: Should Have
- **Authentication Methods**:

**Static Headers**:
```yaml
headers:
  X-API-Key: "${API_KEY}"
  Authorization: "Bearer ${TOKEN}"
```

**OAuth2 Flow**:
```yaml
oauth2:
  client_id: "${CLIENT_ID}"
  client_secret: "${CLIENT_SECRET}"
  token_url: "https://auth.example.com/oauth2/token"
  scopes: ["read", "write"]
```

- **OAuth2 Implementation**:
  1. On first tool call, check for cached token in `.smoaicli/credentials/{tool_name}_token.json`
  2. If token expired or missing, initiate OAuth2 client credentials flow
  3. Store token with expiry in credentials file
  4. Refresh token automatically before expiry
  5. Support OAuth 2.0 and 2.1 specifications

- **Token Storage** (`.smoaicli/credentials/{tool_name}_token.json`):
```json
{
  "access_token": "eyJ...",
  "token_type": "Bearer",
  "expires_at": "2026-02-02T16:30:00Z",
  "refresh_token": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4",
  "scope": "read write"
}
```

- **Resilience**:
  - Configurable timeout per tool (default: 60s)
  - Automatic retry with exponential backoff (max 3 attempts)
  - Initial delay: 1s, multiplier: 2x

- **Acceptance Criteria**:
  - [ ] HTTP POST requests to MCP endpoint
  - [ ] Static header injection from config
  - [ ] OAuth2 client credentials flow implemented
  - [ ] Token caching and automatic refresh
  - [ ] Credentials stored in `.smoaicli/credentials/` with 600 permissions
  - [ ] Timeout configurable per tool
  - [ ] Retry with exponential backoff on transient failures (5xx, timeout)
  - [ ] `require_approval` respected

#### FR-016: Go Plugin Tool Support

- **Description**: Load native Go plugins as tools
- **Priority**: Should Have
- **Platform Support**: macOS, Linux only (Windows not supported)
- **Plugin Contract**:

```go
// Plugin must export this function
func Entrypoint(args string) string

// args: JSON-encoded tool arguments
// returns: JSON-encoded tool result
```

**Example Plugin**:
```go
package main

import (
    "encoding/json"
)

type Args struct {
    Expression string `json:"expression"`
}

type Result struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   string      `json:"error,omitempty"`
}

// Entrypoint is the required exported function
func Entrypoint(args string) string {
    var a Args
    if err := json.Unmarshal([]byte(args), &a); err != nil {
        return toJSON(Result{Success: false, Error: err.Error()})
    }

    result := evaluate(a.Expression)
    return toJSON(Result{Success: true, Data: result})
}

func toJSON(v interface{}) string {
    b, _ := json.Marshal(v)
    return string(b)
}
```

- **Acceptance Criteria**:
  - [ ] Loads `.so` files from configured paths
  - [ ] Validates Entrypoint signature
  - [ ] Arguments passed as JSON string
  - [ ] Result parsed from JSON string
  - [ ] Plugin crashes don't crash CLI (recover with panic handler)
  - [ ] Clear error on Windows: "Go plugins not supported on Windows"
  - [ ] `require_approval` respected

### 4.6 Terminal UI

#### FR-017: UI Abstraction Layer

- **Description**: Abstract rendering and user interaction behind interfaces for future extensibility
- **Priority**: Must Have
- **Interfaces**:

```go
// Renderer handles output display
type Renderer interface {
    RenderMessage(msg Message) error
    RenderStreaming(tokens <-chan string) error
    RenderStatus(status Status) error
    RenderToolApproval(tool ToolCall) (approved bool, always bool, err error)
    Clear() error
}

// InputHandler handles user input
type InputHandler interface {
    ReadMessage() (string, error)
    ReadConfirmation(prompt string) (bool, error)
    OnInterrupt(handler func())
}

// UI combines rendering and input
type UI interface {
    Renderer
    InputHandler
    Run(ctx context.Context) error
}
```

- **Implementations**:
  - `TerminalUI`: Rich TUI using Bubble Tea (v1.0)
  - `WebUI`: Future HTTP/WebSocket server for browser interface
- **Acceptance Criteria**:
  - [ ] Interfaces defined in `internal/ui/interfaces.go`
  - [ ] Terminal implementation fully decoupled from core logic
  - [ ] Core engine accepts UI interface, not concrete type

#### FR-018: Markdown Rendering

- **Description**: Render assistant responses with rich formatting
- **Priority**: Must Have
- **Features**:
  - Headers with visual distinction
  - Code blocks with syntax highlighting
  - Tables with proper alignment
  - Lists (ordered and unordered)
  - Bold, italic, strikethrough
  - Links (displayed, not clickable)
- **Acceptance Criteria**:
  - [ ] All CommonMark elements rendered
  - [ ] Code highlighting for common languages
  - [ ] Graceful fallback on unsupported terminals

#### FR-019: Input Editor

- **Description**: Multi-line input with editing capabilities
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] Multi-line input (Shift+Enter for newline)
  - [ ] Enter submits message
  - [ ] History navigation (up/down arrows)
  - [ ] Ctrl+C cancels current input
  - [ ] Ctrl+D exits CLI

---

## 5. Non-Functional Requirements

### 5.1 Core Requirements

#### NFR-001: Performance - Startup Time

- **Description**: Application startup time with cached model
- **Priority**: Must Have
- **Target**: < 2 seconds from command to first prompt
- **Measurement**: Automated benchmark using `time` command

#### NFR-002: Performance - First Token Latency

- **Description**: Time from user message submit to first response token
- **Priority**: Must Have
- **Target**: < 500ms
- **Measurement**: Instrumented timing in streaming handler

#### NFR-003: Performance - Token Throughput

- **Description**: Token generation speed during inference
- **Priority**: Must Have
- **Target**: >= 20 tokens/second (7B parameter model on Apple Silicon)
- **Measurement**: Tokens per second counter in UI

#### NFR-004: Performance - Memory Usage

- **Description**: Peak memory consumption during inference
- **Priority**: Should Have
- **Target**: < 2x model file size
- **Measurement**: Peak RSS via `ps` or Activity Monitor

#### NFR-005: Scalability - Concurrent Sessions

- **Description**: Support multiple concurrent sessions from different terminals
- **Priority**: Should Have
- **Target**: Unlimited concurrent sessions (limited by system resources)
- **Measurement**: Manual test with multiple terminal instances
- **Notes**: Sessions share config but have independent state

#### NFR-006: Security - Local Operation

- **Description**: No unauthorized network communication
- **Priority**: Must Have
- **Target**: Zero outbound network except explicitly configured MCP HTTP tools
- **Measurement**: Network monitoring during session

#### NFR-007: Security - File Permissions

- **Description**: Sensitive files protected with appropriate permissions
- **Priority**: Must Have
- **Target**: Config/sessions/logs 600, credentials 600, plugins 700
- **Measurement**: `ls -la` verification in tests

#### NFR-008: Security - Credential Storage

- **Description**: OAuth tokens stored securely
- **Priority**: Must Have
- **Target**: Tokens in `.smoaicli/credentials/` with 600 permissions, never logged
- **Measurement**: Code review and file permission check

#### NFR-009: Security - Plugin Isolation

- **Description**: Plugin failures don't crash the main application
- **Priority**: Must Have
- **Target**: Panic recovery for all plugin calls
- **Measurement**: Test with intentionally crashing plugin

#### NFR-010: Reliability - Crash Recovery

- **Description**: Session data preserved on unexpected termination
- **Priority**: Must Have
- **Target**: Session auto-saved after each exchange, resumable
- **Measurement**: Kill process during session, verify resume works

#### NFR-011: Reliability - Signal Handling

- **Description**: Clean shutdown on termination signals
- **Priority**: Must Have
- **Target**: Graceful exit on SIGTERM/SIGINT, session saved
- **Measurement**: Send signals, verify clean exit

### 5.2 Operations Requirements

#### NFR-012: Observability - Logging

- **Description**: Structured logging to file for debugging
- **Priority**: Must Have
- **Target**: Log file in `.smoaicli/logs/smoaicli.log` with configurable levels (debug/info/warn/error)
- **Measurement**: Verify log output at each level
- **Implementation**:
  - Default level: `info`
  - `--verbose` flag sets level to `debug`
  - Structured JSON format for machine parsing
  - Log rotation: New file per day, keep 7 days

#### NFR-013: Debugging - Log Levels

- **Description**: Configurable verbosity for troubleshooting
- **Priority**: Must Have
- **Target**: Four levels (debug, info, warn, error), selectable via config or `--verbose`
- **Measurement**: Verify appropriate messages at each level

#### NFR-014: Deployment - Build System

- **Description**: Makefile-based build and release process
- **Priority**: Must Have
- **Target**: All build, test, install operations via Makefile
- **Measurement**: `make help` lists all targets
- **Targets**:
  - `make build` - Build for current platform
  - `make build-all` - Cross-compile for macOS/Linux/Windows
  - `make test` - Run all tests
  - `make lint` - Run golangci-lint
  - `make install` - Install to local bin
  - `make clean` - Remove build artifacts

#### NFR-015: Resilience - HTTP Retry

- **Description**: Automatic retry for transient MCP HTTP failures
- **Priority**: Must Have
- **Target**: Exponential backoff retry (max 3 attempts, initial 1s delay)
- **Measurement**: Mock server returning 503, verify retries
- **Retry conditions**: HTTP 5xx, connection timeout, connection refused

### 5.3 Quality Requirements

#### NFR-016: Maintainability - Code Quality

- **Description**: Consistent code style and quality
- **Priority**: Must Have
- **Target**: Pass golangci-lint with default configuration
- **Measurement**: `make lint` exits 0

#### NFR-017: Maintainability - Structured Logging

- **Description**: Consistent, parseable log format
- **Priority**: Must Have
- **Target**: JSON structured logs with timestamp, level, message, and context fields
- **Measurement**: Parse log file with `jq`

#### NFR-018: Compatibility - Platform Support

- **Description**: Cross-platform binary availability
- **Priority**: Must Have
- **Measurement**: Build and basic smoke test on each platform

| Platform | Minimum Version | GPU Support | Plugin Support |
|----------|-----------------|-------------|----------------|
| macOS | 12.0 (Monterey) | Metal (Apple Silicon) | Yes |
| Linux | Ubuntu 20.04 / glibc 2.31 | CUDA 11.x, ROCm 5.x | Yes |
| Windows | Windows 10 | CUDA 11.x | No |

---

## 6. Technical Architecture

### 6.1 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                           UI Layer                              │
│  ┌─────────────────────┐    ┌─────────────────────────────┐    │
│  │    TerminalUI       │    │     WebUI (future)          │    │
│  │   (Bubble Tea)      │    │   (HTTP/WebSocket)          │    │
│  └─────────┬───────────┘    └──────────────┬──────────────┘    │
│            │         implements UI          │                   │
│            └───────────────┬────────────────┘                   │
├────────────────────────────┼────────────────────────────────────┤
│                     Core Engine                                 │
│  ┌─────────────┬───────────┴───────────┬──────────────┐        │
│  │   Session   │      Conversation     │    Config    │        │
│  │   Manager   │       Manager         │    Loader    │        │
│  └─────────────┴───────────┬───────────┴──────────────┘        │
│                            │                                    │
│  ┌─────────────────────────┴─────────────────────────┐         │
│  │                  Tool Manager                      │         │
│  │   ┌─────────┐  ┌───────────┐  ┌─────────────┐    │         │
│  │   │MCP Local│  │ MCP HTTP  │  │ Go Plugins  │    │         │
│  │   └─────────┘  │ + OAuth2  │  │ (Unix only) │    │         │
│  │                └───────────┘  └─────────────┘    │         │
│  └───────────────────────────────────────────────────┘         │
├─────────────────────────────────────────────────────────────────┤
│                    Inference Interface                          │
│  ┌─────────────────────┐    ┌─────────────────────┐            │
│  │  llama.cpp server   │    │   External Server   │            │
│  │    (subprocess)     │    │      (HTTP)         │            │
│  └──────────┬──────────┘    └──────────┬──────────┘            │
└─────────────┼───────────────────────────┼───────────────────────┘
              │                           │
      ┌───────┴───────┐           ┌───────┴───────┐
      │ ~/.cache/     │           │  Remote       │
      │   models/     │           │  Server       │
      └───────────────┘           └───────────────┘
```

### 6.2 Technology Stack

| Layer | Technology | Justification |
|-------|------------|---------------|
| Language | Go 1.23+ | Performance, single binary, plugin support |
| TUI Framework | Bubble Tea + Lip Gloss | Rich terminal UI, cross-platform |
| Markdown | Glamour | Goldmark-based, themeable |
| Inference | llama.cpp (via HTTP) | Best local inference performance, Metal/CUDA support |
| Config | Viper + YAML | Standard Go config, env var support |
| CLI | Cobra | Standard Go CLI framework |
| OAuth2 | golang.org/x/oauth2 | Standard OAuth2 library |
| Logging | zerolog | Structured JSON logging, fast |

### 6.3 Key Design Decisions

| Decision | Choice | Alternatives Considered | Rationale |
|----------|--------|------------------------|-----------|
| Inference | llama.cpp server (subprocess) | CGO bindings, Ollama | HTTP interface decouples Go from C++, easier updates |
| Model format | GGUF | Native safetensors | llama.cpp ecosystem, quantization support |
| Plugin format | Go native plugins (.so) | gRPC, WASM | Matches existing go-plugins pattern, lowest latency |
| Session format | JSON | YAML, SQLite | Human-readable, simple tooling, token metrics |
| UI abstraction | Go interfaces | None | Enables future Web UI without core changes |
| Logging | zerolog | logrus, zap | Zero allocation, JSON native, fast |

---

## 7. Data Model

### 7.1 Core Entities

#### Session

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | string | PK, NOT NULL | DateTime-based identifier |
| model | string | NOT NULL | Model name used |
| context_size | int | NOT NULL | Configured context window |
| system_prompt_file | string | NOT NULL | Path to system prompt |
| created_at | timestamp | NOT NULL | Session start time |
| updated_at | timestamp | NOT NULL | Last message time |
| message_count | int | NOT NULL | Total messages sent |
| total_tokens_in | int | NOT NULL | Total input tokens |
| total_tokens_out | int | NOT NULL | Total output tokens |
| messages | []Message | NOT NULL | Conversation history |
| compression_history | []Compression | | Compression events |

#### Message

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| role | string | NOT NULL | "system", "user", "assistant", "tool" |
| content | string | NOT NULL | Message text |
| timestamp | timestamp | NOT NULL | When sent/received |
| tokens_in | int | | Input tokens (user/tool messages) |
| tokens_out | int | | Output tokens (assistant messages) |
| attachments | []Attachment | | Images or files |
| tool_calls | []ToolCall | | Tool invocations (assistant only) |
| tool_call_id | string | | Reference to tool call (tool role only) |

#### ToolCall

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | string | NOT NULL | Unique call identifier |
| name | string | NOT NULL | Tool name |
| arguments | string | NOT NULL | JSON-encoded arguments |

---

## 8. Directory Structure

```
~/.cache/models/                  # Default model storage (configurable)
├── mistral-7b-instruct/
│   └── model.gguf               # Quantized model file
└── llama-3-8b/
    └── model.gguf

.smoaicli/                       # Project-local config
├── config.yaml                  # Configuration file
├── credentials/                 # OAuth tokens (600 permissions)
│   └── enterprise-api_token.json
├── logs/                        # Log files
│   └── smoaicli.log
├── sessions/                    # Saved conversations
│   ├── 2026-02-02_14-30-45_mistral-7b-instruct.json
│   └── 2026-02-02_16-00-00_llama-3-8b.json
└── plugins/                     # Local plugins
    └── calculator.so

AGENT.md                         # Default system prompt (in CWD)
```

---

## 9. UI/UX Requirements

### 9.1 Screen Layout

```
┌─────────────────────────────────────────────────────────────┐
│ smoaicli │ mistral-7b │ 12.5k/128k tokens │ msg #24 │ 14:32 │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│ You: What is the capital of France?                         │
│                                                             │
│ Assistant: The capital of France is **Paris**. It's the     │
│ largest city in France and serves as the country's major    │
│ center of commerce, arts, and culture.                      │
│                                                             │
│ You: Calculate 25 * 4                                       │
│                                                             │
│ [Tool: calculator.evaluate] {"expression": "25*4"}          │
│ → Result: 100                                               │
│                                                             │
│ Assistant: 25 × 4 = **100**                                 │
│                                                             │
├─────────────────────────────────────────────────────────────┤
│ > Type your message... (Shift+Enter for newline)            │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 9.2 Tool Approval Dialog

```
┌─────────────────────────────────────────────────────────────┐
│ ⚠ Tool Approval Required                                    │
├─────────────────────────────────────────────────────────────┤
│ Tool: enterprise-api.query                                  │
│ Arguments:                                                  │
│   {                                                         │
│     "query": "SELECT * FROM users LIMIT 10"                 │
│   }                                                         │
├─────────────────────────────────────────────────────────────┤
│ Allow execution? (y)es / (n)o / (a)lways for this session   │
└─────────────────────────────────────────────────────────────┘
```

### 9.3 Key Interactions

| Action | Trigger | Result |
|--------|---------|--------|
| Submit message | Enter | Send to model |
| New line | Shift+Enter | Add line to input |
| Cancel generation | Ctrl+C | Stop streaming, keep partial |
| Exit | Ctrl+D | Save session, quit |
| Scroll up | Page Up / Mouse | View history |
| Approve tool | y | Execute tool once |
| Reject tool | n | Return error to model |
| Always approve | a | Auto-approve tool for session |

### 9.4 Status Bar Elements

- Application name and version
- Current model name
- Token usage (current/max)
- Message count
- Current time

### 9.5 Accessibility

CLI applications are inherently keyboard-accessible. No additional WCAG compliance is required for v1.0.

---

## 10. Dependencies

### 10.1 External Services

| Service | Purpose | Criticality | Fallback |
|---------|---------|-------------|----------|
| llama.cpp server | Inference engine | Critical | None (required) |
| MCP HTTP servers | Remote tools | Optional | Disable those tools |
| OAuth2 providers | Tool authentication | Per-tool | Tool disabled without auth |

### 10.2 Third-Party Libraries

| Library | Purpose | License |
|---------|---------|---------|
| Bubble Tea | TUI framework | MIT |
| Lip Gloss | Styling | MIT |
| Glamour | Markdown rendering | MIT |
| Cobra | CLI parsing | Apache 2.0 |
| Viper | Configuration | MIT |
| golang.org/x/oauth2 | OAuth2 client | BSD-3-Clause |
| zerolog | Structured logging | MIT |

---

## 11. Risks & Mitigations

| Risk | Probability | Impact | Mitigation | Owner |
|------|-------------|--------|------------|-------|
| llama.cpp API changes | Medium | High | Pin version, abstract interface | Sebastien MORAND |
| Go plugin limitations (no Windows) | High | Medium | Document limitation, MCP alternative | Sebastien MORAND |
| Model format fragmentation | Medium | Medium | Support GGUF as primary, conversion docs | Sebastien MORAND |
| Large context memory usage | Medium | Medium | Document requirements, warn on startup | Sebastien MORAND |
| OAuth2 token security | Low | High | Strict file permissions, no logging tokens | Sebastien MORAND |

---

## 12. Success Metrics

### Key Performance Indicators (KPIs)

| Metric | Baseline | Target | Measurement |
|--------|----------|--------|-------------|
| Startup time | N/A (new project) | < 2s | Automated benchmark |
| First token latency | N/A (new project) | < 500ms | Automated benchmark |
| Successful session resume | N/A (new project) | 100% | E2E test |
| Clean shutdown | N/A (new project) | No data loss | E2E test |
| Token counting accuracy | N/A (new project) | 100% | Unit test |

### Success Criteria for v1.0

- [ ] All CLI flags functional
- [ ] Config file fully supported
- [ ] Session save/resume works reliably
- [ ] Context compression maintains coherence
- [ ] At least one tool type working
- [ ] Runs on macOS, Linux, Windows without issues
- [ ] All E2E tests passing
- [ ] golangci-lint passes

---

## 13. End-to-End Test Specifications

**MANDATORY**: All tests in this section must pass before any release. Implementation cannot be considered complete until 100% of these tests succeed.

### Test Environment Setup

- Tests run against a small test model (e.g., TinyLlama or similar)
- Tests use isolated `.smoaicli-test/` directory
- Tests clean up after themselves

### Basic Functionality Tests

#### TS-001: CLI Help Display
- **Priority**: Critical
- **Preconditions**: smoaicli binary built
- **Input**: `smoaicli --help`
- **Expected**: Help text displays all flags with descriptions, exit code 0
- **Validates**: FR-001

#### TS-002: Missing Model Error
- **Priority**: Critical
- **Preconditions**: No config file, llama.cpp available
- **Input**: `smoaicli -m nonexistent-model`
- **Expected**: Clear error message "Model 'nonexistent-model' not found in ~/.cache/models", exit code 1
- **Validates**: FR-003

#### TS-003: Missing llama.cpp Error
- **Priority**: Critical
- **Preconditions**: llama-server not in PATH
- **Input**: `smoaicli`
- **Expected**: Error message "llama-server not found. Install from: https://github.com/ggml-org/llama.cpp", exit code 1
- **Validates**: FR-003

#### TS-004: Config File Loading
- **Priority**: Critical
- **Preconditions**: Valid `.smoaicli/config.yaml` with custom model and context
- **Input**: `smoaicli` (no flags)
- **Expected**: Uses model and context from config
- **Validates**: FR-002

#### TS-005: CLI Override Config
- **Priority**: Critical
- **Preconditions**: Config with `model: model-a`, `context: 4096`
- **Input**: `smoaicli -m model-b -C 8192`
- **Expected**: Uses model-b with 8192 context
- **Validates**: FR-001, FR-002

### Model Loading Tests

#### TS-034: Model Loading Progress
- **Priority**: Critical
- **Preconditions**: Valid model in cache directory
- **Input**: Start session with model
- **Expected**: Loading progress indicator displayed, model loads successfully
- **Validates**: FR-004

#### TS-035: Model Discovery
- **Priority**: Critical
- **Preconditions**: Multiple models in cache directory
- **Input**: `smoaicli --help` or invalid model name
- **Expected**: Available models listed in output
- **Validates**: FR-004

### Inference Backend Tests

#### TS-036: Backend Interface Abstraction
- **Priority**: Critical
- **Preconditions**: Code inspection
- **Input**: Review `internal/inference/` package
- **Expected**: Backend interface exists, llama.cpp implements it
- **Validates**: FR-005

#### TS-037: llama-server Auto-Start
- **Priority**: Critical
- **Preconditions**: llama-server in PATH, no server running
- **Input**: Start session
- **Expected**: llama-server subprocess started automatically
- **Validates**: FR-005

#### TS-038: Clean Subprocess Shutdown
- **Priority**: Critical
- **Preconditions**: Session active with llama-server subprocess
- **Input**: Exit cleanly with Ctrl+D
- **Expected**: llama-server subprocess terminated, no orphan processes
- **Validates**: FR-005

### UI Abstraction Tests

#### TS-039: UI Interface Definition
- **Priority**: Critical
- **Preconditions**: Code inspection
- **Input**: Review `internal/ui/interfaces.go`
- **Expected**: Renderer, InputHandler, UI interfaces defined as specified
- **Validates**: FR-017

#### TS-040: Core Engine UI Decoupling
- **Priority**: Critical
- **Preconditions**: Code inspection
- **Input**: Review core engine initialization
- **Expected**: Core accepts UI interface, not TerminalUI concrete type
- **Validates**: FR-017

### Conversation Tests

#### TS-006: Basic Conversation
- **Priority**: Critical
- **Preconditions**: Valid model, llama.cpp running
- **Input**: Start session, send "Hello", wait for response
- **Expected**: Model responds, response is markdown-rendered
- **Validates**: FR-006, FR-018

#### TS-007: System Prompt Injection
- **Priority**: Critical
- **Preconditions**: `AGENT.md` with "You are a pirate"
- **Input**: Start session, send "Who are you?"
- **Expected**: Response reflects pirate persona, datetime in system prompt
- **Validates**: FR-007

#### TS-008: Message Counter
- **Priority**: Critical
- **Preconditions**: Active session
- **Input**: Send 3 messages in session
- **Expected**: Status bar shows "msg #3", session file has `message_count: 3`
- **Validates**: FR-007, FR-008

#### TS-009: Token Counting
- **Priority**: Critical
- **Preconditions**: Active session
- **Input**: Send message, receive response
- **Expected**: Session JSON contains `tokens_in` and `tokens_out` for each message, totals updated
- **Validates**: FR-008

### Session Management Tests

#### TS-010: Session Auto-Save
- **Priority**: Critical
- **Preconditions**: Active session
- **Input**: Start session, send message, exit cleanly (Ctrl+D)
- **Expected**: Session file exists in `.smoaicli/sessions/` with correct format
- **Validates**: FR-008

#### TS-011: Session Resume by ID
- **Priority**: Critical
- **Preconditions**: Existing session with known datetime
- **Input**: `smoaicli -r 2026-02-02_14-30-45`
- **Expected**: Previous messages displayed, counter continues
- **Validates**: FR-009

#### TS-012: Session Continue Last
- **Priority**: Critical
- **Preconditions**: At least one existing session
- **Input**: `smoaicli -c`
- **Expected**: Most recent session loaded
- **Validates**: FR-009

#### TS-013: Conflicting Resume Flags
- **Priority**: Critical
- **Preconditions**: None
- **Input**: `smoaicli -r 2026-02-02_14-30-45 -c`
- **Expected**: Error "Cannot use both -r and -c", exit code 1
- **Validates**: FR-001

### Context Compression Tests

#### TS-014: Context Warning
- **Priority**: Critical
- **Preconditions**: Config with small context (1024 tokens)
- **Input**: Send messages until 80% capacity
- **Expected**: Warning displayed about approaching limit
- **Validates**: FR-010

#### TS-015: Context Compression Trigger
- **Priority**: Critical
- **Preconditions**: Config with small context, `keep_recent: 2`
- **Input**: Send messages until 90% capacity
- **Expected**: Compression occurs, recent 2 messages intact, summary created
- **Validates**: FR-011

### Tool Tests

#### TS-016: MCP Local Tool Discovery
- **Priority**: Critical
- **Preconditions**: MCP local tool configured in config
- **Input**: Start session
- **Expected**: Tool available to model, schema loaded
- **Validates**: FR-014

#### TS-017: Tool Execution No Approval
- **Priority**: Critical
- **Preconditions**: Tool with `require_approval: false`
- **Input**: Trigger tool use
- **Expected**: Tool executes immediately, result returned to model
- **Validates**: FR-012, FR-013

#### TS-018: Tool Approval Required
- **Priority**: Critical
- **Preconditions**: Tool with `require_approval: true`
- **Input**: Trigger tool use, respond "y"
- **Expected**: Approval prompt shown, tool executes after approval
- **Validates**: FR-013

#### TS-019: Tool Approval Denied
- **Priority**: Critical
- **Preconditions**: Tool with `require_approval: true`
- **Input**: Trigger tool use, respond "n"
- **Expected**: Tool not executed, error message sent to model
- **Validates**: FR-013

#### TS-020: Tool Always Approve
- **Priority**: Critical
- **Preconditions**: Tool with `require_approval: true`
- **Input**: Trigger tool use, respond "a", trigger again
- **Expected**: First prompt shown, second execution automatic
- **Validates**: FR-013

#### TS-021: Multi-Turn Tool Loop
- **Priority**: Critical
- **Preconditions**: Tool configured, model supports function calling
- **Input**: Query that requires multiple tool calls
- **Expected**: Model calls tools iteratively, final response incorporates all results
- **Validates**: FR-012

#### TS-022: Go Plugin Loading
- **Priority**: Critical
- **Preconditions**: Test plugin built, configured in config
- **Platform**: macOS/Linux only
- **Input**: Start session
- **Expected**: Plugin loaded, tool available
- **Validates**: FR-016

#### TS-023: Go Plugin Error Windows
- **Priority**: Critical
- **Preconditions**: Plugin configured
- **Platform**: Windows only
- **Input**: Start session
- **Expected**: Clear error "Go plugins not supported on Windows"
- **Validates**: FR-016

### OAuth2 Tests

#### TS-024: OAuth2 Token Acquisition
- **Priority**: Critical
- **Preconditions**: MCP HTTP tool with OAuth2 config, mock auth server
- **Input**: First tool call
- **Expected**: Token acquired, stored in `.smoaicli/credentials/`, tool executes
- **Validates**: FR-015

#### TS-025: OAuth2 Token Reuse
- **Priority**: Critical
- **Preconditions**: Valid token in credentials
- **Input**: Tool call
- **Expected**: Existing token used, no auth request
- **Validates**: FR-015

#### TS-026: OAuth2 Token Refresh
- **Priority**: Critical
- **Preconditions**: Expired token with refresh token in credentials
- **Input**: Tool call
- **Expected**: Token refreshed automatically, tool executes
- **Validates**: FR-015

### UI Tests

#### TS-027: Streaming Output
- **Priority**: Critical
- **Preconditions**: Active session
- **Input**: Send message
- **Expected**: Tokens appear progressively, not all at once
- **Validates**: FR-006

#### TS-028: Interrupt Generation
- **Priority**: Critical
- **Preconditions**: Response being generated
- **Input**: Send message, press Ctrl+C during generation
- **Expected**: Generation stops, partial response saved
- **Validates**: FR-006

#### TS-029: Clean Exit
- **Priority**: Critical
- **Preconditions**: Active session
- **Input**: Press Ctrl+D
- **Expected**: Session saved, clean exit code 0
- **Validates**: FR-019

#### TS-030: Markdown Code Block
- **Priority**: Critical
- **Preconditions**: Active session
- **Input**: Ask for code example
- **Expected**: Code block rendered with syntax highlighting
- **Validates**: FR-018

### Configuration Tests

#### TS-031: Environment Variable Expansion
- **Priority**: Critical
- **Preconditions**: Config with `${HOME}` in path
- **Input**: Start session
- **Expected**: Variable expanded correctly
- **Validates**: FR-002

#### TS-032: Custom Models Cache
- **Priority**: Critical
- **Preconditions**: Config with `models_cache: /custom/path`, model in that path
- **Input**: Start session
- **Expected**: Models loaded from custom path
- **Validates**: FR-002, FR-004

#### TS-033: Invalid Config YAML
- **Priority**: Critical
- **Preconditions**: Malformed YAML in config
- **Input**: `smoaicli`
- **Expected**: Clear error with line number
- **Validates**: FR-002

### Resilience Tests

#### TS-041: HTTP Retry on 503
- **Priority**: Critical
- **Preconditions**: Mock MCP HTTP server returning 503 twice, then 200
- **Input**: Trigger MCP HTTP tool call
- **Expected**: Retries with backoff, succeeds on third attempt
- **Validates**: FR-015, NFR-015

#### TS-042: HTTP Timeout Handling
- **Priority**: Critical
- **Preconditions**: Mock MCP HTTP server with 5s delay, tool timeout 2s
- **Input**: Trigger MCP HTTP tool call
- **Expected**: Timeout after 2s, retry, eventually fail with clear error
- **Validates**: FR-015, NFR-015

### Logging Tests

#### TS-043: Log File Creation
- **Priority**: Critical
- **Preconditions**: No existing log file
- **Input**: Start session
- **Expected**: Log file created in `.smoaicli/logs/smoaicli.log`
- **Validates**: NFR-012

#### TS-044: Verbose Mode
- **Priority**: Critical
- **Preconditions**: None
- **Input**: `smoaicli --verbose`
- **Expected**: Debug level logs written to file
- **Validates**: NFR-012, NFR-013

---

## 14. Glossary

| Term | Definition |
|------|------------|
| GGUF | GPT-Generated Unified Format, used by llama.cpp |
| MCP | Model Context Protocol - Anthropic's tool protocol |
| Context window | Maximum tokens the model can process at once |
| Token | Basic unit of text for LLMs (~4 characters) |
| Agentic loop | Pattern where model iteratively calls tools and reasons |
| A2A | Agent-to-Agent protocol for inter-agent communication |
| OAuth2 | Authorization framework for secure API access |
| Exponential backoff | Retry strategy where delay doubles after each attempt |

---

## 15. Revision History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0.0 | 2026-02-02 | Sebastien MORAND | Initial draft |
| 1.1.0 | 2026-02-02 | Sebastien MORAND | Added: tool approval, OAuth2, token metrics, E2E tests, UI abstraction. Removed: user stories, milestones, image support. Resolved open questions. |
| 1.2.0 | 2026-02-02 | Sebastien MORAND | Compliance update: Added NFR-XXX IDs (18 NFRs), expanded NFR categories (observability, debugging, deployment, resilience, maintainability), added Owner to risks, Baseline to metrics, Priority to all tests, added 11 new tests (TS-034 to TS-044), clarified accessibility stance. |

---

## Appendix A: Configuration Reference

### Complete config.yaml Example

```yaml
# Model cache directory
models_cache: "~/.cache/models"

# Model configuration
model: "mistral-7b-instruct"
context: 131072

# System prompt
system_prompt: "AGENT.md"

# Tool configuration
tools_enabled: true

# Logging
logging:
  level: "info"  # debug, info, warn, error
  file: ".smoaicli/logs/smoaicli.log"

# Inference backend
backend:
  type: "llama-server"  # or "external"
  # For llama-server (subprocess)
  llama_server_path: "/usr/local/bin/llama-server"
  gpu_layers: -1  # -1 = all layers on GPU
  # For external server
  # server_url: "http://localhost:8080"

# Tools
tools:
  mcp_local:
    - name: "filesystem"
      command: "mcp-server-filesystem"
      args: ["--root", "${HOME}"]
      timeout: 30s
      require_approval: false

  mcp_http:
    - name: "search"
      url: "http://localhost:9000/mcp"
      timeout: 60s
      require_approval: true
      retry:
        max_attempts: 3
        backoff: "exponential"
        initial_delay: 1s
      headers:
        Authorization: "Bearer ${SEARCH_TOKEN}"

    - name: "enterprise"
      url: "https://api.enterprise.com/mcp"
      timeout: 120s
      require_approval: true
      retry:
        max_attempts: 3
        backoff: "exponential"
        initial_delay: 1s
      oauth2:
        client_id: "${ENTERPRISE_CLIENT_ID}"
        client_secret: "${ENTERPRISE_CLIENT_SECRET}"
        token_url: "https://auth.enterprise.com/oauth2/token"
        scopes: ["mcp.read", "mcp.write"]

  plugins:
    - name: "calculator"
      path: "~/.smoaicli/plugins/calculator.so"
      description: "Perform mathematical calculations"
      require_approval: false
      schema:
        type: object
        properties:
          expression:
            type: string
            description: "Mathematical expression to evaluate"

# Context compression
compression:
  enabled: true
  threshold: 0.9  # Trigger at 90% capacity
  keep_recent: 10  # Keep last N messages intact

# UI preferences
ui:
  theme: "auto"  # auto, dark, light
  show_tokens: true
  show_time: true
```

## Appendix B: Tool Approval Implementation

### Configuration

Per-tool `require_approval` flag:
- `true`: User must approve each execution
- `false` (default): Executes immediately

### Approval Flow

```
┌─────────────────────────────────────────────────────────────┐
│                    Model requests tool                       │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
              ┌───────────────────────┐
              │  require_approval?    │
              └───────────┬───────────┘
                    │           │
                 false        true
                    │           │
                    ▼           ▼
              ┌─────────┐  ┌─────────────────┐
              │ Execute │  │ Check session   │
              │ tool    │  │ auto-approve    │
              └────┬────┘  └────────┬────────┘
                   │          │           │
                   │       approved    not approved
                   │          │           │
                   │          ▼           ▼
                   │    ┌─────────┐  ┌─────────────┐
                   │    │ Execute │  │ Prompt user │
                   │    │ tool    │  │ y/n/a       │
                   │    └────┬────┘  └──────┬──────┘
                   │         │         │    │    │
                   │         │        y    n    a
                   │         │         │    │    │
                   │         │         ▼    │    ▼
                   │         │    Execute   │  Add to session
                   │         │    tool      │  auto-approve
                   │         │         │    │    │
                   │         │         │    │    ▼
                   │         │         │    │  Execute
                   │         │         │    │  tool
                   │         │         │    │    │
                   │         │         │    ▼    │
                   │         │         │  Return │
                   │         │         │  error  │
                   │         │         │  to     │
                   │         │         │  model  │
                   └─────────┴─────────┴────┴────┘
                                    │
                                    ▼
                          ┌─────────────────┐
                          │ Return result   │
                          │ to model        │
                          └─────────────────┘
```

### Session Auto-Approve Storage

```go
type Session struct {
    // ... other fields
    AutoApprovedTools map[string]bool `json:"-"` // Not persisted
}
```

Auto-approve state is session-scoped and not persisted to disk for security.
