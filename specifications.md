# smoaicli - Specifications

> **Version**: 2.0.0
> **Last Updated**: 2026-02-11
> **Status**: Draft
> **Owner**: Sebastien MORAND

---

## 1. Overview

**Summary**: A local-first AI chat CLI using local models with rich terminal UI, conversation persistence, and extensible tool support.

**Purpose**: Provide a Claude Code / Gemini CLI-like conversational experience that runs entirely locally with no cloud dependencies, supporting MCP tools and native plugins for extensibility.

---

## 2. Problem & Scope

### 2.1 Current Pain Points

1. **Privacy concerns**: Cloud-based AI assistants require sending data to external servers
2. **Offline unavailability**: Existing CLIs (Claude Code, Gemini CLI) require internet connectivity
3. **Cost**: API-based solutions incur per-token costs for heavy users
4. **Limited extensibility**: Existing solutions have rigid tool integration patterns

### 2.2 Target Users

| User Type | Description | Primary Needs |
|-----------|-------------|---------------|
| Developers | Technical users comfortable with CLI | Local inference, tool integration, session management |
| Privacy-conscious users | Users wanting AI without cloud | 100% local operation, no data leakage |
| Power users | Heavy AI users | Cost-free unlimited usage, customization |

**Note**: Architecture supports future Web UI frontend for broader user reach.

### 2.3 Impact of Not Solving

- Users must choose between privacy and AI assistance
- No offline-capable rich AI chat experience exists for CLI users
- Tool integration remains fragmented across different AI CLIs

### 2.4 Goals (In Scope)

1. **Local-only inference**: Run models from configurable cache directory
2. **Rich terminal UI**: Markdown rendering, syntax highlighting, abstracted for future Web UI
3. **Session management**: Auto-save conversations, resume capability
4. **Tool extensibility**: Support MCP (local + HTTP with OAuth2) and native plugins
5. **Context management**: Automatic compression when approaching context limits
6. **Cross-platform**: macOS, Linux, and Windows compatible
7. **Human-in-the-loop**: Optional tool approval before execution
8. **Usage tracking**: Token counting and response timing per message

### 2.5 Non-Goals (Out of Scope)

1. **Code generation/IDE features**: This is a communication tool, not a dev assistant
2. **Cloud/API model support**: No OpenAI, Anthropic, or other cloud APIs
3. **Model training/fine-tuning**: Only inference
4. **GUI application**: CLI only (Web UI is future consideration)
5. **Image/multimodal support**: Not in v1.0 (can be added via MCP tools)
6. **Accessibility (WCAG)**: Not applicable for CLI application

### 2.6 Future Considerations

- Web UI mode (serve locally) - architecture prepared with UI abstraction
- A2A (Agent-to-Agent) compatibility mode
- Model downloading/management
- Multi-model conversations (routing)
- Voice input/output

---

## 3. Functional Requirements

### 3.1 CLI Interface

#### FR-001: Command-line Arguments

- **Description**: Parse and validate command-line arguments with priority: CLI > config > defaults
- **Priority**: Must Have
- **Arguments**:

| Flag | Long | Type | Default | Description |
|------|------|------|---------|-------------|
| `-m` | `--model` | string | from config | Model name in models cache directory |
| `-C` | `--context` | int | 131072 (128k) | Context window size in tokens |
| `-r` | `--resume` | string | - | Resume session by ID |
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

- **Description**: Load configuration from a YAML file in the application data directory
- **Priority**: Must Have
- **Default Paths**:

| Path | Purpose | Configurable |
|------|---------|--------------|
| `~/.local/share/smoaicli/` | Application data (config, credentials, plugins) | `SMOAICLI_DATA_DIR` env var |
| `~/.cache/smoaicli/` | Ephemeral data (sessions, logs) | `SMOAICLI_CACHE_DIR` env var |

- **Acceptance Criteria**:
  - [ ] YAML parsed without error
  - [ ] Missing file is not an error (use defaults)
  - [ ] Invalid YAML reports clear error with line number
  - [ ] Environment variable expansion in values (`${VAR}`)
  - [ ] Base directories configurable via environment variables
  - [ ] Tilde (`~`) expansion in all path values

#### FR-003: Startup Validation

- **Description**: Validate environment before starting conversation
- **Priority**: Must Have
- **Checks**:
  1. Inference server binary available in PATH or configured path
  2. Model file exists in cache directory
  3. System prompt file readable (if specified)
  4. Config file valid (if exists)
- **Acceptance Criteria**:
  - [ ] Clear, user-friendly error messages for each failure
  - [ ] Suggests installation steps if inference server missing
  - [ ] Lists available models if specified model not found
  - [ ] Exit code 1 on validation failure

### 3.2 Model Inference

#### FR-004: Model Loading

- **Description**: Load and initialize models from configurable cache directory
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] Discovers models in configurable models directory
  - [ ] Supports GGUF model format
  - [ ] Reports clear error if model not found
  - [ ] Shows loading progress indicator
  - [ ] Validates model compatibility

#### FR-005: Inference Backend

- **Description**: Abstract inference behind a backend interface for flexibility
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] Backend interface defined for swappability
  - [ ] Inference server started automatically if not running
  - [ ] GPU acceleration detected and used when available
  - [ ] Clean shutdown of subprocess on exit

#### FR-006: Streaming Generation

- **Description**: Stream tokens as they are generated
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] First token appears within 500ms of request
  - [ ] Tokens render immediately as received
  - [ ] Ctrl+C interrupts generation cleanly
  - [ ] Partial response preserved in history on interrupt

### 3.3 Conversation Management

#### FR-007: System Prompt Injection

- **Description**: Inject system prompt with dynamic metadata at conversation start
- **Priority**: Must Have
- **System Prompt Format**:

```
CURRENT DATETIME: 2026-02-02T14:30:45+01:00
MESSAGE COUNT: 0

[Contents of system prompt file]
```

- **Acceptance Criteria**:
  - [ ] Datetime in ISO 8601 format with timezone
  - [ ] Message count updated each turn
  - [ ] System file loaded from CWD or config path
  - [ ] Error if system file not found (unless using default and default missing)

#### FR-008: Session Auto-Save

- **Description**: Automatically persist conversations to disk with token metrics
- **Priority**: Must Have
- **Storage**: JSON files in the cache directory under `sessions/`
- **File Naming**: `{YYYYMMDD}-{HHMMSS}-{uid}.json`
- **Session Data**:
  - Session ID, model name, context size, system prompt file
  - Created/updated timestamps
  - Message count, total input/output tokens
  - Full message history with per-message token counts
  - Compression history events
- **Acceptance Criteria**:
  - [ ] Saved after each complete exchange
  - [ ] Atomic write (temp file + rename)
  - [ ] Directory created if missing with 700 permissions
  - [ ] File permissions 600 (user only)
  - [ ] Token counts accurate per message
  - [ ] Running totals maintained

#### FR-009: Session Resume

- **Description**: Restore previous conversation state
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] `-r ID` loads exact session
  - [ ] `-c` loads most recent session
  - [ ] Context restored including compressed history
  - [ ] Message counter continues from saved value
  - [ ] Token counters continue from saved values
  - [ ] System prompt re-injected with current datetime

### 3.4 Context Management

#### FR-010: Context Window Tracking

- **Description**: Monitor token usage against context limit
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] Token count displayed in status bar
  - [ ] Warning at 80% capacity
  - [ ] Compression triggered at configurable threshold (default 90%)

#### FR-011: Context Compression

- **Description**: Summarize older messages when approaching context limit
- **Priority**: Must Have
- **Strategy**:
  1. Keep last N messages (configurable, default 10) intact
  2. Summarize older messages using the model itself
  3. Store compression event in session history
  4. Summary becomes new "early context" block
- **Acceptance Criteria**:
  - [ ] Recent messages preserved verbatim
  - [ ] Summary captures key information from older messages
  - [ ] Compression logged in session file
  - [ ] User notified when compression occurs
  - [ ] Can disable compression (truncate instead) via config

### 3.5 Tool System

#### FR-012: Multi-Turn Tool Execution (Agentic Loop)

- **Description**: Support iterative tool calling where model can call tools and continue reasoning
- **Priority**: Must Have
- **Flow**:
  1. Model generates response
  2. If response contains tool call(s):
     a. Check approval flag for each tool
     b. If approval required, prompt user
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
  - [ ] Tool crash does not crash the application

#### FR-013: Tool Approval (Human-in-the-Loop)

- **Description**: Optional user approval before tool execution
- **Priority**: Must Have
- **Configuration**: Per-tool `require_approval` flag (default: `false`)
- **Approval Options**: yes (execute once), no (reject), always (auto-approve for session)
- **Acceptance Criteria**:
  - [ ] `require_approval: true` prompts user before each call
  - [ ] `require_approval: false` (default) executes immediately
  - [ ] "always" option auto-approves tool for rest of session
  - [ ] "no" returns error message to model
  - [ ] Approval state not persisted across sessions

#### FR-014: MCP Local Tool Support

- **Description**: Load and execute MCP tools from local server processes
- **Priority**: Should Have
- **Acceptance Criteria**:
  - [ ] Spawns MCP server subprocess
  - [ ] Communicates via standard MCP transport protocol
  - [ ] Tool schemas exposed to model
  - [ ] Tool results injected into conversation
  - [ ] `require_approval` respected
  - [ ] Server crash handled gracefully with error message to model

#### FR-015: MCP HTTP Tool Support

- **Description**: Connect to remote MCP servers via HTTP with authentication and resilience
- **Priority**: Should Have
- **Authentication Methods**: Static headers (API keys, bearer tokens) and OAuth2 (client credentials flow)
- **Resilience**: Configurable timeout per tool, automatic retry with exponential backoff
- **Acceptance Criteria**:
  - [ ] HTTP requests to MCP endpoint
  - [ ] Static header injection from config
  - [ ] OAuth2 client credentials flow implemented
  - [ ] Token caching and automatic refresh
  - [ ] Credentials stored securely with 600 permissions
  - [ ] Timeout configurable per tool
  - [ ] Retry with exponential backoff on transient failures (5xx, timeout)
  - [ ] `require_approval` respected

#### FR-016: Native Plugin Support

- **Description**: Load native plugins as tools
- **Priority**: Should Have
- **Platform Support**: macOS, Linux only (Windows not supported)
- **Acceptance Criteria**:
  - [ ] Loads plugin files from configured paths
  - [ ] Validates plugin entry point signature
  - [ ] Arguments passed as JSON string, result parsed from JSON string
  - [ ] Plugin crashes don't crash CLI (panic recovery)
  - [ ] Clear error on unsupported platforms
  - [ ] `require_approval` respected

### 3.6 Terminal UI

#### FR-017: UI Abstraction Layer

- **Description**: Abstract rendering and user interaction behind interfaces for future extensibility
- **Priority**: Must Have
- **Required Interfaces**:
  - **Renderer**: Display messages, stream tokens, show status, prompt tool approval, show system messages, clear screen, copy to clipboard, update context usage
  - **InputHandler**: Read user messages, register interrupt handler
  - **EventHandler**: Process user messages
  - **UI**: Combines Renderer + InputHandler, provides main loop, model ready/error notifications
- **Acceptance Criteria**:
  - [ ] Interfaces defined in UI package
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

- **Description**: Multi-line input with editing capabilities and keyboard shortcuts
- **Priority**: Must Have
- **Keyboard Shortcuts**:

| Shortcut | Action |
|----------|--------|
| Enter | Send message |
| Shift+Enter | New line in input |
| Up/Down | Navigate input history |
| Ctrl+Y | Copy last assistant response to clipboard |
| Ctrl+C | Quit |
| Esc | Clear input |

- **Acceptance Criteria**:
  - [ ] Multi-line input (Shift+Enter for newline)
  - [ ] Enter submits message
  - [ ] History navigation (up/down arrows)
  - [ ] Copy shortcut functional
  - [ ] Ctrl+C exits cleanly

### 3.7 In-App Commands

#### FR-020: In-App Command System

- **Description**: Support slash commands during conversation for runtime management
- **Priority**: Must Have
- **Commands**:

| Command | Description |
|---------|-------------|
| `/clear` | Clear the screen |
| `/copy` | Copy last assistant response to clipboard |
| `/copy all` | Copy entire conversation to clipboard |
| `/mcp:add <name> <cmd> [args]` | Add local MCP server |
| `/mcp:del <name>` | Remove MCP server |
| `/mcp:list` | List configured MCPs |
| `/plugin:add <name> <path>` | Add native plugin |
| `/plugin:del <name>` | Remove plugin |
| `/plugin:list` | List plugins |
| `/tools:list` | List all available tools by provider |
| `/model <name>` | Change model and reload backend |
| `/conf:write` | Save config to disk |
| `/conf:reload` | Reload config from file |
| `/help` | Show command help |
| `/quit`, `/exit` | Exit application |

- **Acceptance Criteria**:
  - [ ] All commands parse correctly with arguments
  - [ ] Unknown commands return clear error with help hint
  - [ ] Command errors do not crash the application
  - [ ] Tool management commands trigger reload
  - [ ] `/model` triggers backend reload

### 3.8 Standard Tools

#### FR-021: Standard Tools Plugin

- **Description**: Provide a built-in set of system tools for file operations, command execution, and utilities
- **Priority**: Must Have
- **Tools**:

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

- **Acceptance Criteria**:
  - [ ] All 13 tools available when tools enabled
  - [ ] Standard plugin requires approval by default
  - [ ] Each tool validates input arguments
  - [ ] File operations handle errors gracefully
  - [ ] `execute` captures stdout, stderr, and exit code

### 3.9 Response Feedback

#### FR-022: Response Statistics Display

- **Description**: Show response time and token count below each assistant message
- **Priority**: Should Have
- **Acceptance Criteria**:
  - [ ] Response time displayed (e.g., "2.3s")
  - [ ] Token count displayed (e.g., "142 tokens")
  - [ ] Context window usage updated after each response
  - [ ] Stats appear inline without disrupting conversation flow

#### FR-023: Session Exit Summary

- **Description**: Display aggregate statistics when exiting a session
- **Priority**: Should Have
- **Acceptance Criteria**:
  - [ ] Total tokens used (input + output) displayed
  - [ ] Response time stats (min, max, average) displayed
  - [ ] Summary shown on clean exit

#### FR-024: Model Loading Feedback

- **Description**: Show model loading state and duration during startup
- **Priority**: Must Have
- **Acceptance Criteria**:
  - [ ] "Model Loading..." state shown during startup
  - [ ] User input blocked until model is ready
  - [ ] Load duration displayed once ready (e.g., "Model loaded in 4.2s")
  - [ ] Clear error message if loading fails
  - [ ] Title bar shows model name and context window size

---

## 4. Non-Functional Requirements

### 4.1 Core Requirements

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
- **Measurement**: Peak RSS via system monitoring tools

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

- **Description**: All application files protected with strict permissions
- **Priority**: Must Have
- **Target**:

| Resource | Permission | Rationale |
|----------|-----------|-----------|
| Directories | 700 | User-only access |
| Config files | 600 | May contain env var references to secrets |
| Session files | 600 | Contain full conversation history |
| Log files | 600 | May contain debug-level sensitive data |
| Credential files | 600 | Contain OAuth tokens |
| Plugin directories | 755 | Need execute permission |

- **Measurement**: `ls -la` verification in tests

#### NFR-008: Security - Credential Storage

- **Description**: OAuth tokens stored securely
- **Priority**: Must Have
- **Target**: Tokens in credentials directory with 600 permissions, never logged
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

### 4.2 Operations Requirements

#### NFR-012: Observability - Logging

- **Description**: Structured logging to file for debugging
- **Priority**: Must Have
- **Target**: Session-oriented log files in cache directory with configurable levels (debug/info/warn/error)
- **Measurement**: Verify log output at each level
- **Details**:
  - Default level: `info`
  - `--verbose` flag sets level to `debug`
  - Structured JSON format for machine parsing
  - Session-oriented naming: `{session-id}-app.log`, `{session-id}-llama.log`

#### NFR-013: Debugging - Log Levels

- **Description**: Configurable verbosity for troubleshooting
- **Priority**: Must Have
- **Target**: Four levels (debug, info, warn, error), selectable via config or `--verbose`
- **Measurement**: Verify appropriate messages at each level

#### NFR-014: Deployment - Build System

- **Description**: Build and release process via build automation
- **Priority**: Must Have
- **Target**: All build, test, install operations via Makefile
- **Measurement**: `make help` lists all targets
- **Required Targets**: build, build-all, test, lint, install, clean

#### NFR-015: Resilience - HTTP Retry

- **Description**: Automatic retry for transient MCP HTTP failures
- **Priority**: Must Have
- **Target**: Exponential backoff retry (max 3 attempts, initial 1s delay)
- **Measurement**: Mock server returning 503, verify retries
- **Retry conditions**: HTTP 5xx, connection timeout, connection refused

### 4.3 Quality Requirements

#### NFR-016: Maintainability - Code Quality

- **Description**: Consistent code style and quality via automated linting
- **Priority**: Must Have
- **Target**: Pass linting with default configuration
- **Measurement**: `make lint` exits 0

#### NFR-017: Maintainability - Structured Logging

- **Description**: Consistent, parseable log format
- **Priority**: Must Have
- **Target**: JSON structured logs with timestamp, level, message, and context fields
- **Measurement**: Parse log file programmatically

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

## 5. Tests

### 5.1 Coverage Summary

| FR | Description | Happy Path | Error Path | Edge Cases |
|----|-------------|:---:|:---:|:---:|
| FR-001 | CLI Arguments | TS-001, TS-005 | TS-013 | - |
| FR-002 | Configuration | TS-004, TS-005, TS-031, TS-032 | TS-033 | - |
| FR-003 | Startup Validation | TS-045 | TS-002, TS-003 | - |
| FR-004 | Model Loading | TS-034 | TS-035 | - |
| FR-005 | Inference Backend | TS-037 | TS-038 | TS-036 |
| FR-006 | Streaming | TS-006, TS-027 | TS-028 | - |
| FR-007 | System Prompt | TS-007 | TS-046 | TS-008 |
| FR-008 | Session Auto-Save | TS-010 | TS-047 | TS-009 |
| FR-009 | Session Resume | TS-011, TS-012 | TS-013 | - |
| FR-010 | Context Tracking | TS-014 | - | TS-048 |
| FR-011 | Compression | TS-015 | - | TS-049 |
| FR-012 | Agentic Loop | TS-017, TS-021 | TS-050 | TS-051 |
| FR-013 | Tool Approval | TS-018, TS-020 | TS-019 | - |
| FR-014 | MCP Local | TS-016, TS-053 | TS-052 | - |
| FR-015 | MCP HTTP | TS-024, TS-025 | TS-041, TS-042 | TS-026 |
| FR-016 | Plugins | TS-022 | TS-023, TS-060 | - |
| FR-017 | UI Abstraction | TS-039, TS-040 | - | - |
| FR-018 | Markdown | TS-030 | - | TS-054 |
| FR-019 | Input Editor | TS-029, TS-055 | - | TS-056 |
| FR-020 | In-App Commands | TS-057 | TS-058 | - |
| FR-021 | Standard Plugin | TS-059 | TS-060 | - |
| FR-022 | Response Stats | TS-061 | - | - |
| FR-023 | Exit Summary | TS-062 | - | - |
| FR-024 | Model Loading UI | TS-063 | TS-064 | - |

### 5.2 Test Environment Setup

- Tests run against a small test model (e.g., TinyLlama or similar)
- Tests use isolated temporary directory for data/cache
- Tests clean up after themselves
- Build tag `e2e` separates E2E tests from unit tests

### 5.3 Test Scenarios

#### Basic Functionality Tests

##### TS-001: CLI Help Display
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: smoaicli binary built
- **Input**: `smoaicli --help`
- **Expected**: Help text displays all flags with descriptions, exit code 0
- **Validates**: FR-001

##### TS-002: Missing Model Error
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: No config file, inference server available
- **Input**: `smoaicli -m nonexistent-model`
- **Expected**: Clear error message indicating model not found, lists available models, exit code 1
- **Validates**: FR-003

##### TS-003: Missing Inference Server Error
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Inference server not in PATH
- **Input**: `smoaicli`
- **Expected**: Error message with installation instructions, exit code 1
- **Validates**: FR-003

##### TS-004: Config File Loading
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Valid config YAML with custom model and context
- **Input**: `smoaicli` (no flags)
- **Expected**: Uses model and context from config
- **Validates**: FR-002

##### TS-005: CLI Override Config
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Config with `model: model-a`, `context: 4096`
- **Input**: `smoaicli -m model-b -C 8192`
- **Expected**: Uses model-b with 8192 context
- **Validates**: FR-001, FR-002

#### Model Loading Tests

##### TS-034: Model Loading Progress
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Valid model in cache directory
- **Input**: Start session with model
- **Expected**: Loading progress indicator displayed, model loads successfully
- **Validates**: FR-004

##### TS-035: Invalid Model Error
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Invalid or corrupted model file in cache directory
- **Input**: `smoaicli -m corrupted-model`
- **Expected**: Clear error about model incompatibility or corruption
- **Validates**: FR-004

#### Inference Backend Tests

##### TS-036: Backend Interface Abstraction
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Code inspection via unit test
- **Input**: Verify backend interface exists and is implemented
- **Expected**: Backend interface defined, implementation satisfies it
- **Validates**: FR-005

##### TS-037: Inference Server Auto-Start
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Inference server binary available, no server running
- **Input**: Start session
- **Expected**: Server subprocess started automatically
- **Validates**: FR-005

##### TS-038: Clean Subprocess Shutdown
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Session active with server subprocess
- **Input**: Exit cleanly
- **Expected**: Server subprocess terminated, no orphan processes
- **Validates**: FR-005

#### UI Abstraction Tests

##### TS-039: UI Interface Definition
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Code inspection via unit test
- **Input**: Verify UI interfaces (Renderer, InputHandler, EventHandler, UI) exist
- **Expected**: All interfaces defined with required methods
- **Validates**: FR-017

##### TS-040: Core Engine UI Decoupling
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Code inspection via unit test
- **Input**: Verify core engine initialization
- **Expected**: Core accepts UI interface, not concrete type
- **Validates**: FR-017

#### Conversation Tests

##### TS-006: Basic Conversation
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Valid model, inference server running
- **Input**: Start session, send "Hello", wait for response
- **Expected**: Model responds, response is markdown-rendered
- **Validates**: FR-006, FR-018

##### TS-007: System Prompt Injection
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: System prompt file with "You are a pirate"
- **Input**: Start session, send "Who are you?"
- **Expected**: Response reflects pirate persona, datetime in system prompt
- **Validates**: FR-007

##### TS-008: Message Counter
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session
- **Input**: Send 3 messages in session
- **Expected**: Status bar shows message count of 3, session file has correct count
- **Validates**: FR-007, FR-008

##### TS-009: Token Counting
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session
- **Input**: Send message, receive response
- **Expected**: Session data contains token counts per message, totals updated
- **Validates**: FR-008

#### Session Management Tests

##### TS-010: Session Auto-Save
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session with auto-save enabled
- **Input**: Start session, send message, exit cleanly
- **Expected**: Session file exists in sessions directory with correct format and 600 permissions
- **Validates**: FR-008

##### TS-011: Session Resume by ID
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Existing session with known ID
- **Input**: `smoaicli -r <session-id>`
- **Expected**: Previous messages displayed, counter continues
- **Validates**: FR-009

##### TS-012: Session Continue Last
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: At least one existing session
- **Input**: `smoaicli -c`
- **Expected**: Most recent session loaded
- **Validates**: FR-009

##### TS-013: Conflicting Resume Flags
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: None
- **Input**: `smoaicli -r some-id -c`
- **Expected**: Error "Cannot use both -r and -c", exit code 1
- **Validates**: FR-001

#### Context Compression Tests

##### TS-014: Context Warning
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Config with small context (1024 tokens)
- **Input**: Send messages until 80% capacity
- **Expected**: Warning displayed about approaching limit
- **Validates**: FR-010

##### TS-015: Context Compression Trigger
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Config with small context, `keep_recent: 2`
- **Input**: Send messages until 90% capacity
- **Expected**: Compression occurs, recent 2 messages intact, summary created
- **Validates**: FR-011

#### Tool Tests

##### TS-016: MCP Local Tool Discovery
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: MCP local tool configured in config
- **Input**: Start session
- **Expected**: Tool available to model, schema loaded
- **Validates**: FR-014

##### TS-017: Tool Execution No Approval
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Tool with `require_approval: false`
- **Input**: Trigger tool use
- **Expected**: Tool executes immediately, result returned to model
- **Validates**: FR-012, FR-013

##### TS-018: Tool Approval Required
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Tool with `require_approval: true`
- **Input**: Trigger tool use, respond "y"
- **Expected**: Approval prompt shown, tool executes after approval
- **Validates**: FR-013

##### TS-019: Tool Approval Denied
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Tool with `require_approval: true`
- **Input**: Trigger tool use, respond "n"
- **Expected**: Tool not executed, error message sent to model
- **Validates**: FR-013

##### TS-020: Tool Always Approve
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Tool with `require_approval: true`
- **Input**: Trigger tool use, respond "a", trigger again
- **Expected**: First prompt shown, second execution automatic
- **Validates**: FR-013

##### TS-021: Multi-Turn Tool Loop
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Tool configured, model supports function calling
- **Input**: Query that requires multiple tool calls
- **Expected**: Model calls tools iteratively, final response incorporates all results
- **Validates**: FR-012

##### TS-022: Plugin Loading
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Test plugin built, configured in config
- **Platform**: macOS/Linux only
- **Input**: Start session
- **Expected**: Plugin loaded, tool available
- **Validates**: FR-016

##### TS-023: Plugin Error Unsupported Platform
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Plugin configured
- **Platform**: Windows only
- **Input**: Start session
- **Expected**: Clear error about plugins not supported on this platform
- **Validates**: FR-016

#### OAuth2 Tests

##### TS-024: OAuth2 Token Acquisition
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: MCP HTTP tool with OAuth2 config, mock auth server
- **Input**: First tool call
- **Expected**: Token acquired, stored in credentials directory with 600 permissions, tool executes
- **Validates**: FR-015

##### TS-025: OAuth2 Token Reuse
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Valid token in credentials
- **Input**: Tool call
- **Expected**: Existing token used, no auth request
- **Validates**: FR-015

##### TS-026: OAuth2 Token Refresh
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Expired token with refresh token in credentials
- **Input**: Tool call
- **Expected**: Token refreshed automatically, tool executes
- **Validates**: FR-015

#### UI Tests

##### TS-027: Streaming Output
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session
- **Input**: Send message
- **Expected**: Tokens appear progressively, not all at once
- **Validates**: FR-006

##### TS-028: Interrupt Generation
- **Priority**: Critical
- **Type**: Manual
- **Preconditions**: Response being generated
- **Input**: Send message, press Ctrl+C during generation
- **Expected**: Generation stops, partial response saved
- **Validates**: FR-006

##### TS-029: Clean Exit
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session
- **Input**: Send `/quit` command
- **Expected**: Session saved, clean exit code 0
- **Validates**: FR-019

##### TS-030: Markdown Code Block
- **Priority**: Critical
- **Type**: Both
- **Preconditions**: Active session
- **Input**: Ask for code example
- **Expected**: Code block rendered with syntax highlighting
- **Validates**: FR-018

#### Configuration Tests

##### TS-031: Environment Variable Expansion
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Config with `${HOME}` in path
- **Input**: Start session
- **Expected**: Variable expanded correctly
- **Validates**: FR-002

##### TS-032: Custom Models Cache
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Config with custom models_cache path, model in that path
- **Input**: Start session
- **Expected**: Models loaded from custom path
- **Validates**: FR-002, FR-004

##### TS-033: Invalid Config YAML
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Malformed YAML in config
- **Input**: `smoaicli`
- **Expected**: Clear error with line number
- **Validates**: FR-002

#### Resilience Tests

##### TS-041: HTTP Retry on 503
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Mock MCP HTTP server returning 503 twice, then 200
- **Input**: Trigger MCP HTTP tool call
- **Expected**: Retries with backoff, succeeds on third attempt
- **Validates**: FR-015, NFR-015

##### TS-042: HTTP Timeout Handling
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Mock MCP HTTP server with 5s delay, tool timeout 2s
- **Input**: Trigger MCP HTTP tool call
- **Expected**: Timeout after 2s, retry, eventually fail with clear error
- **Validates**: FR-015, NFR-015

#### Logging Tests

##### TS-043: Log File Creation
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: No existing log file
- **Input**: Start session
- **Expected**: Log file created in cache logs directory with 600 permissions
- **Validates**: NFR-012

##### TS-044: Verbose Mode
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: None
- **Input**: `smoaicli --verbose`
- **Expected**: Debug level logs written to file
- **Validates**: NFR-012, NFR-013

#### New Tests - Error & Edge Cases

##### TS-045: Successful Startup Validation
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Valid model, inference server available, valid config
- **Input**: `smoaicli -m valid-model`
- **Expected**: All validations pass, session starts normally
- **Validates**: FR-003

##### TS-046: Missing System Prompt Error
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Non-default system prompt file specified but missing
- **Input**: `smoaicli -s nonexistent.md`
- **Expected**: Clear error indicating file not found, exit code 1
- **Validates**: FR-007

##### TS-047: Session Save Permission Error
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Sessions directory with read-only permissions
- **Input**: Send message, trigger auto-save
- **Expected**: Error logged, session continues without crash
- **Validates**: FR-008

##### TS-048: Context at Boundary Values
- **Priority**: High
- **Type**: Automated
- **Preconditions**: Config with small context
- **Input**: Send messages to reach exactly 80% and 100% capacity
- **Expected**: Warning at 80%, compression or truncation at threshold, no crash at 100%
- **Validates**: FR-010

##### TS-049: Compression Disabled (Truncate Fallback)
- **Priority**: High
- **Type**: Automated
- **Preconditions**: Config with `compression.enabled: false`, small context
- **Input**: Send messages until context full
- **Expected**: Oldest messages truncated, recent messages preserved, no compression
- **Validates**: FR-011

##### TS-050: Tool Crash During Execution
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Tool configured that panics or returns invalid data
- **Input**: Trigger the crashing tool
- **Expected**: Error message sent to model, application continues
- **Validates**: FR-012

##### TS-051: Agentic Loop Max Iterations
- **Priority**: High
- **Type**: Automated
- **Preconditions**: Tool that always requests another tool call
- **Input**: Trigger infinite tool loop
- **Expected**: Loop terminates at max iterations, final response or error displayed
- **Validates**: FR-012

##### TS-052: MCP Local Server Crash
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: MCP local server that crashes on tool call
- **Input**: Trigger tool call to crashing server
- **Expected**: Error message to model, application continues, server error logged
- **Validates**: FR-014

##### TS-053: MCP Local Tool Execution
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Working MCP local server configured
- **Input**: Trigger tool call
- **Expected**: Tool executes, result returned to model
- **Validates**: FR-014

##### TS-054: Markdown Edge Cases
- **Priority**: High
- **Type**: Both
- **Preconditions**: Active session
- **Input**: Ask for response with nested code blocks, large tables, long inline code
- **Expected**: All elements render without crashes or corruption
- **Validates**: FR-018

##### TS-055: Multi-line Input
- **Priority**: Critical
- **Type**: Manual
- **Preconditions**: Active session
- **Input**: Type text, press Shift+Enter, type more text, press Enter
- **Expected**: Multi-line message sent correctly
- **Validates**: FR-019

##### TS-056: Input History Navigation
- **Priority**: High
- **Type**: Manual
- **Preconditions**: Active session with 3+ previous messages
- **Input**: Press Up arrow repeatedly, then Down
- **Expected**: Previous inputs recalled in order, navigation wraps correctly
- **Validates**: FR-019

##### TS-057: In-App Command Execution
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session
- **Input**: Execute `/help`, `/mcp:list`, `/plugin:list`, `/tools:list`
- **Expected**: Each command returns appropriate output
- **Validates**: FR-020

##### TS-058: Unknown Command Error
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Active session
- **Input**: Execute `/nonexistent`
- **Expected**: Error message "unknown command: /nonexistent (type /help for available commands)"
- **Validates**: FR-020

##### TS-059: Standard Plugin Tool Execution
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Standard plugin loaded
- **Input**: Execute `current_datetime` tool, `get_cwd` tool
- **Expected**: Returns current datetime, returns current working directory
- **Validates**: FR-021

##### TS-060: Plugin Crash Recovery
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Plugin that panics during execution
- **Input**: Trigger the crashing plugin
- **Expected**: Panic recovered, error returned to model, CLI continues
- **Validates**: FR-016, FR-021

##### TS-061: Response Stats Displayed
- **Priority**: High
- **Type**: Both
- **Preconditions**: Active session
- **Input**: Send message, receive response
- **Expected**: Response time and token count shown below assistant message
- **Validates**: FR-022

##### TS-062: Session Exit Summary
- **Priority**: High
- **Type**: Both
- **Preconditions**: Active session with 3+ exchanges
- **Input**: Exit via `/quit`
- **Expected**: Summary with total tokens, min/max/avg response times displayed
- **Validates**: FR-023

##### TS-063: Model Loading State
- **Priority**: Critical
- **Type**: Both
- **Preconditions**: Valid model
- **Input**: Start session
- **Expected**: "Model Loading..." shown, load duration displayed when ready, title bar updated
- **Validates**: FR-024

##### TS-064: Model Loading Failure
- **Priority**: Critical
- **Type**: Automated
- **Preconditions**: Model that fails to load (e.g., insufficient memory)
- **Input**: Start session
- **Expected**: Clear error message, clean exit
- **Validates**: FR-024

### 5.4 Untestable Requirements

All requirements are testable. No untestable requirements identified.

Performance NFRs (NFR-001 through NFR-004) are testable via automated benchmarks but results are hardware-dependent. Tests should verify the measurement mechanism exists rather than enforcing absolute targets on CI.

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
| Language | Go 1.25 | Performance, single binary, plugin support |
| TUI Framework | Bubble Tea + Lip Gloss | Rich terminal UI, cross-platform |
| Markdown | Glamour | Goldmark-based, themeable |
| Inference | llama.cpp (via HTTP) | Best local inference performance, Metal/CUDA support |
| Config | Viper + YAML | Standard Go config, env var support |
| CLI | Cobra | Standard Go CLI framework |
| OAuth2 | golang.org/x/oauth2 | Standard OAuth2 library |
| Logging | zerolog | Structured JSON logging, fast |

### 6.3 Key Design Decisions

| Decision | Choice | Alternatives Considered | Rationale | Addresses |
|----------|--------|------------------------|-----------|-----------|
| Inference | llama.cpp server (subprocess) | CGO bindings, Ollama | HTTP interface decouples Go from C++, easier updates | FR-005 |
| Model format | GGUF | Native safetensors | llama.cpp ecosystem, quantization support | FR-004 |
| Plugin format | Go native plugins (.so) | gRPC, WASM | Matches existing go-plugins pattern, lowest latency | FR-016 |
| Session format | JSON | YAML, SQLite | Human-readable, simple tooling, token metrics | FR-008 |
| UI abstraction | Go interfaces | None | Enables future Web UI without core changes | FR-017 |
| Logging | zerolog | logrus, zap | Zero allocation, JSON native, fast | NFR-012, NFR-017 |
| Data directory | XDG-inspired split | Single directory | Separates config (persistent) from cache (ephemeral) | FR-002 |
| File permissions | Strict 600 | Mixed by sensitivity | Maximum privacy for local-first security model | NFR-007 |

### 6.4 Module Descriptions

#### 6.4.1 UI Layer (Terminal)

**Package**: `internal/ui/terminal`

**Interfaces** (defined in `internal/ui/interfaces.go`):

```go
type Renderer interface {
    RenderMessage(msg Message) error
    RenderStreaming(ctx context.Context, tokens <-chan string) error
    RenderStatus(status Status) error
    RenderToolApproval(req tools.ApprovalRequest) (approved bool, always bool, err error)
    RenderSystemMessage(msg string)
    ClearScreen()
    CopyToClipboard(copyLast, copyAll bool)
    UpdateContextUsage(promptTokens int)
}

type InputHandler interface {
    ReadMessage(ctx context.Context) (string, error)
    OnInterrupt(handler func())
}

type EventHandler interface {
    HandleMessage(ctx context.Context, userMsg string) error
}

type UI interface {
    Renderer
    InputHandler
    Run(ctx context.Context, handler EventHandler) error
    NotifyReady(loadDuration time.Duration)
    NotifyLoadError(err error)
}
```

**Screen Layout**:

```
┌─────────────────────────────────────────────────────────────┐
│ smoaicli │ model-name │ 12.5k/128k tokens │ msg #24 │ 14:32│
├─────────────────────────────────────────────────────────────┤
│                                                             │
│ You: What is the capital of France?                         │
│                                                             │
│ Assistant: The capital of France is **Paris**.               │
│ ── 0.8s │ 42 tokens │ ctx: 1.2k ──                         │
│                                                             │
├─────────────────────────────────────────────────────────────┤
│ > Type your message... (Shift+Enter for newline)            │
└─────────────────────────────────────────────────────────────┘
```

**Status Bar Elements**: Application name, model name, token usage (current/max), message count, current time.

#### 6.4.2 Core Engine

**Package**: `internal/app`

**Responsibilities**: Orchestrates all components. Initializes session, backend, conversation, tools, commands, and UI. Runs main loop. Handles reload and cleanup.

**Interaction Flow**:
1. Initialize components (session → backend → conversation → tools → commands → UI)
2. Start backend asynchronously, notify UI when ready
3. Run UI main loop (blocks until exit)
4. On exit: save session, stop backend, close tools

#### 6.4.3 Inference Backend

**Package**: `internal/inference` (interface), `internal/inference/llamacpp` (implementation)

**Backend Interface**:

```go
type Backend interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    IsReady(ctx context.Context) bool
    Generate(ctx context.Context, req GenerateRequest, w io.Writer) (*GenerateResponse, error)
    GenerateStream(ctx context.Context, req GenerateRequest, tokens chan<- string) (*GenerateResponse, error)
    CountTokens(ctx context.Context, text string) (int, error)
}
```

**llama.cpp Implementation**: Manages llama-server subprocess lifecycle, communicates via HTTP API. Session-oriented log files for server output.

#### 6.4.4 Tool System

**Package**: `internal/tools` (manager), `internal/tools/mcp/local`, `internal/tools/mcp/http`, `internal/tools/plugin`

**Provider Interface**:

```go
type ToolProvider interface {
    Name() string
    Initialize(ctx context.Context) error
    Tools(ctx context.Context) ([]ToolDefinition, error)
    Execute(ctx context.Context, toolName string, arguments string) (*ToolResult, error)
    RequiresApproval() bool
    Close(ctx context.Context) error
}
```

**MCP Local**: Spawns MCP server as subprocess, communicates via stdin/stdout JSON-RPC.

**MCP HTTP**: HTTP POST to MCP endpoint. Supports static headers and OAuth2 client credentials flow. Token cached in `~/.local/share/smoaicli/credentials/{tool_name}_token.json` with format:

```json
{
  "access_token": "eyJ...",
  "token_type": "Bearer",
  "expires_at": "2026-02-02T16:30:00Z",
  "refresh_token": "...",
  "scope": "read write"
}
```

**Go Plugin**: Loads `.so` files via Go plugin system. Entry point: `func Entrypoint(args string) string`. macOS/Linux only.

**Plugin Contract**:

```go
// Plugin must export this function
func Entrypoint(args string) string
// args: JSON-encoded tool arguments
// returns: JSON-encoded tool result
```

#### 6.4.5 Data Storage

**Session Model**:

| Field | Type | Description |
|-------|------|-------------|
| id | string | DateTime-based identifier (YYYYMMDD-HHMMSS-uid) |
| name | string | Optional session name |
| model_path | string | Model name used |
| system_prompt | string | System prompt file path |
| created_at | timestamp | Session start time |
| updated_at | timestamp | Last message time |
| messages | []Message | Conversation history |
| metadata | map[string]string | Arbitrary metadata |

**Message Model**:

| Field | Type | Description |
|-------|------|-------------|
| role | string | "system", "user", "assistant", "tool" |
| content | string | Message text |
| timestamp | timestamp | When sent/received |
| tokens_in | int | Input tokens (user/tool messages) |
| tokens_out | int | Output tokens (assistant messages) |
| tool_calls | []ToolCall | Tool invocations (assistant only) |
| tool_call_id | string | Reference to tool call (tool role only) |

**ToolCall Model**:

| Field | Type | Description |
|-------|------|-------------|
| id | string | Unique call identifier |
| name | string | Tool name |
| arguments | string | JSON-encoded arguments |

**Note**: Token tracking fields (`tokens_in`, `tokens_out`) are defined in the spec but not yet implemented in the `Session` struct. Implementation is planned.

### 6.5 Identity & Permissions

This is a single-user local CLI application. There is no multi-user authentication.

**Tool Approval Model**:

| Concept | Description |
|---------|-------------|
| Default | Tools execute without approval (`require_approval: false`) |
| Per-tool approval | Configurable via `require_approval: true` in config |
| Session auto-approve | User can select "always" to auto-approve a tool for the session |
| Auto-approve patterns | Config-level regex patterns for auto-approval |
| Persistence | Auto-approve state is session-scoped, never persisted to disk |

**Approval Flow**:

```
Model requests tool
        │
        ▼
  require_approval?
   false │    true
        │      │
        ▼      ▼
   Execute   Check session auto-approve
   tool      │           │
             approved    not approved
             │           │
             ▼           ▼
           Execute    Prompt user (y/n/a)
           tool       │    │    │
                     y    n    a
                      │    │    │
                      ▼    ▼    ▼
                   Exec  Error  Add to auto-approve + Exec
```

**OAuth2 Credential Access**: Managed internally by MCP HTTP provider. Token files stored with 600 permissions. Tokens never appear in logs.

### 6.6 Dependencies

#### External Services

| Service | Purpose | Criticality | Fallback |
|---------|---------|-------------|----------|
| llama.cpp server | Inference engine | Critical | None (required) |
| MCP HTTP servers | Remote tools | Optional | Disable those tools |
| OAuth2 providers | Tool authentication | Per-tool | Tool disabled without auth |

#### Third-Party Libraries

| Library | Purpose | License |
|---------|---------|---------|
| Bubble Tea | TUI framework | MIT |
| Lip Gloss | Styling | MIT |
| Glamour | Markdown rendering | MIT |
| Cobra | CLI parsing | Apache 2.0 |
| Viper | Configuration | MIT |
| golang.org/x/oauth2 | OAuth2 client | BSD-3-Clause |
| zerolog | Structured logging | MIT |
| golang.design/x/clipboard | Clipboard access | MIT |

### 6.7 Observability

#### Log Format

Structured JSON with required fields:

```json
{"level":"info","time":"2026-02-02T14:30:45Z","component":"app","message":"Session initialized","session_id":"20260202-143045-a1b2"}
```

Required fields: `level`, `time`, `component`, `message`.
Optional context fields: `session_id`, `tool`, `provider`, `error`, `duration`.

#### Log Organization

- Log directory: `~/.cache/smoaicli/logs/`
- Naming: `{session-id}-app.log` (application), `{session-id}-llama.log` (inference server)
- Permissions: 600

#### Metrics (In-Application)

| Metric | Location | Purpose |
|--------|----------|---------|
| Response time | Per assistant message | User feedback (FR-022) |
| Token count | Per assistant message | Usage tracking (FR-022) |
| Context usage | Status bar | Capacity awareness (FR-010) |
| Load duration | Startup | Startup performance (FR-024) |
| Session totals | Exit summary | Aggregate usage (FR-023) |

#### Alerting

Not applicable for CLI application. Users monitor via log files and in-app stats.

### 6.8 DevOps

#### Repository

- **Hosting**: GitHub
- **URL**: https://github.com/smorand/smoaicli

#### Branching Strategy

- **Single branch**: `main`
- **Push policy**: Push after each feature or fix is complete and tests pass
- **No PRs required**: Solo developer workflow

#### Build Automation

Makefile-based with these targets (aligned with NFR-014):

| Target | Description |
|--------|-------------|
| `make build` | Build for current platform |
| `make build-all` | Cross-compile for macOS/Linux/Windows |
| `make test` | Run functional tests |
| `make test-unit` | Run Go unit tests |
| `make lint` | Run linter |
| `make check` | Run fmt, vet, lint, and test |
| `make install` | Install to local bin |
| `make clean` | Remove build artifacts |
| `make plugins` | Build Go plugins |
| `make install-plugins` | Install plugins to data directory |

#### CI/CD

Local only. No CI/CD pipeline. All checks run locally via `make check` before push.

#### Environments

| Environment | Purpose | Deploy Method |
|-------------|---------|---------------|
| Local (dev) | Development and testing | `make build` |
| Local (installed) | Daily use | `make install` |

### 6.9 Code Structure

**Primary Skill**: Go (golang)

**Project Layout**:

```
smoaicli/
├── cmd/
│   └── smoaicli/main.go   # Entry point (minimal)
├── internal/
│   ├── app/               # Application orchestration (6.4.2)
│   ├── cli/               # CLI command definitions (Cobra)
│   ├── commands/           # In-app command handler (/commands)
│   ├── config/            # Viper configuration
│   ├── inference/         # Backend interface + llama.cpp impl (6.4.3)
│   │   └── llamacpp/      # llama.cpp server management
│   ├── session/           # Session persistence (JSON)
│   ├── conversation/      # Message history + prompt management
│   ├── compression/       # Context compression
│   ├── tools/             # Tool registry + execution (6.4.4)
│   │   ├── mcp/local/     # MCP stdio transport
│   │   ├── mcp/http/      # MCP HTTP + OAuth2
│   │   └── plugin/        # Go plugin loader
│   ├── ui/                # UI interfaces (6.4.1)
│   │   └── terminal/      # Bubble Tea implementation
│   └── logging/           # zerolog wrapper
├── pkg/plugin/            # Plugin SDK contract
├── plugins/
│   └── standard/          # Standard tools plugin (FR-021)
└── test/e2e/              # E2E test specs
```

**Conventions** (inherited from Go skill):

- Packages: lowercase single words
- Files: snake_case
- Types: PascalCase
- Functions: PascalCase (exported), camelCase (private)
- Error handling: Always wrap with context (`fmt.Errorf("operation failed: %w", err)`)
- Unit tests: `*_test.go` in same package
- E2E tests: `test/e2e/` with `//go:build e2e` tag

---

## 7. Risks & Mitigations

| Risk | Probability | Impact | Mitigation | Owner |
|------|-------------|--------|------------|-------|
| llama.cpp API changes | Medium | High | Pin version, abstract interface | Sebastien MORAND |
| Go plugin limitations (no Windows) | High | Medium | Document limitation, MCP alternative | Sebastien MORAND |
| Model format fragmentation | Medium | Medium | Support GGUF as primary, conversion docs | Sebastien MORAND |
| Large context memory usage | Medium | Medium | Document requirements, warn on startup | Sebastien MORAND |
| OAuth2 token security | Low | High | Strict file permissions, no logging tokens | Sebastien MORAND |

---

## 8. Success Metrics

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
- [ ] Linter passes

---

## 9. Glossary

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

## 10. Revision History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0.0 | 2026-02-02 | Sebastien MORAND | Initial draft |
| 1.1.0 | 2026-02-02 | Sebastien MORAND | Added: tool approval, OAuth2, token metrics, E2E tests, UI abstraction. Removed: user stories, milestones, image support. Resolved open questions. |
| 1.2.0 | 2026-02-02 | Sebastien MORAND | Compliance update: Added NFR-XXX IDs (18 NFRs), expanded NFR categories, added 11 new tests (TS-034 to TS-044). |
| 2.0.0 | 2026-02-11 | Sebastien MORAND | Major restructure: Reorganized to match specification template (sections 1-6). Made FRs solution-agnostic (moved tech details to section 6). Added FR-020 (In-App Commands), FR-021 (Standard Tools), FR-022 (Response Stats), FR-023 (Exit Summary), FR-024 (Model Loading UI). Added architecture sections 6.4-6.9 (module descriptions, identity, dependencies, observability, DevOps, code structure). Added Addresses column to design decisions. Fixed paths: `~/.local/share/smoaicli/` (data) and `~/.cache/smoaicli/` (cache). Strict 600 file permissions. Updated Go to 1.25. Added test coverage summary (5.1), test types, untestable section (5.4). Added 20 new test scenarios (TS-045 to TS-064) for error/edge cases. Updated UI interfaces to match code. |

---

## Appendix A: Configuration Reference

### Default Paths

| Path | Purpose | Env Override |
|------|---------|-------------|
| `~/.local/share/smoaicli/config.yaml` | Configuration file | `SMOAICLI_DATA_DIR` |
| `~/.local/share/smoaicli/credentials/` | OAuth tokens (600) | `SMOAICLI_DATA_DIR` |
| `~/.local/share/smoaicli/plugins/` | Go plugins | `SMOAICLI_DATA_DIR` |
| `~/.cache/smoaicli/sessions/` | Session files (600) | `SMOAICLI_CACHE_DIR` |
| `~/.cache/smoaicli/logs/` | Log files (600) | `SMOAICLI_CACHE_DIR` |
| `~/.cache/models/` | Model files | `models_cache` config |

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

# Inference backend
inference:
  backend: "llamacpp"
  server_path: "llama-server"
  host: "127.0.0.1"
  port: 8080
  start_timeout: "5m"
  request_timeout: "5m"
  batch_size: 512
  threads: 0  # 0 = auto

# Session
session:
  data_dir: "~/.cache/smoaicli/sessions"
  auto_save: true
  max_sessions: 100

# Conversation
conversation:
  temperature: 0.7
  top_p: 0.9
  repeat_penalty: 1.1

# Logging
logging:
  level: "info"  # debug, info, warn, error
  dir: "~/.cache/smoaicli/logs"

# Tools
tools:
  plugin_path: "~/.local/share/smoaicli/plugins"
  auto_approve: []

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
      path: "calculator.so"  # Resolved relative to plugin_path
      require_approval: false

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
