# Architecture

## Design Principles

1. **Local-first**: All inference happens locally via llama.cpp
2. **Interface-driven**: Core components defined by interfaces for testability
3. **Plugin-friendly**: Extensible tool system via MCP and Go plugins
4. **Resource-efficient**: Streaming responses, context compression

## Key Interfaces

### Backend (inference/backend.go)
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

### ToolProvider (tools/provider.go)
```go
type ToolProvider interface {
    Name() string
    Initialize(ctx context.Context) error
    Close(ctx context.Context) error
    Tools(ctx context.Context) ([]ToolDefinition, error)
    Execute(ctx context.Context, toolName string, arguments string) (*ToolResult, error)
    RequiresApproval() bool
}
```

### UI (ui/interfaces.go)
```go
type UI interface {
    Renderer
    InputHandler
    Run(ctx context.Context, handler EventHandler) error
}
```

## Component Lifecycle

1. **Startup**: config → logging → backend → session → conversation → tools → UI
2. **Shutdown**: UI → tools → session save → backend

## Message Flow

```
User Input → Conversation.AddUserMessage
          → Backend.GenerateStream
          → (optional) Tool Execution
          → UI.RenderStreaming
          → Conversation.AddAssistantMessage
```

## Tool System

### Provider Types
- **MCP Local**: stdio subprocess (JSON-RPC over stdin/stdout)
- **MCP HTTP**: HTTP transport with optional OAuth2
- **Go Plugins**: Native Go plugin loading (Unix only)

### Tool Approval
- Per-tool approval with "always" option
- Pattern-based auto-approve via regex
- Provider can override RequiresApproval()
