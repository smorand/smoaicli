# Tool System

## Overview

smoaicli supports tools via three provider types:
1. MCP Local (stdio)
2. MCP HTTP (with OAuth2)
3. Go Plugins

## MCP Protocol

Uses JSON-RPC 2.0 over:
- **Local**: stdin/stdout with subprocess
- **HTTP**: POST requests to server endpoint

### Key MCP Methods
- `initialize` - Establish connection
- `tools/list` - Get available tools
- `tools/call` - Execute a tool

## Configuration

```yaml
tools:
  enabled: true
  auto_approve:
    - "read_.*"      # Pattern-based
    - "safe_tool"    # Exact match

  mcp_local:
    - name: filesystem
      command: npx
      args: ["-y", "@modelcontextprotocol/server-filesystem", "/dir"]
      env: ["DEBUG=true"]

  mcp_http:
    - name: remote
      url: https://mcp.example.com
      auth:
        type: oauth2
        client_id: xxx
        client_secret: xxx
        token_url: https://auth.example.com/token
        scopes: ["tools:read", "tools:execute"]

  plugins:
    - name: custom
      path: /path/to/plugin.so
```

## Go Plugin Interface

Plugins must export:
```go
func NewProvider(logger plugin.Logger) plugin.Provider
```

See `pkg/plugin/contract.go` for the full interface.

## Adding a New Tool Provider

1. Implement `tools.ToolProvider` interface
2. Register in `app.initTools()` or via config
3. Tools are automatically exposed to the model

## Tool Execution Flow

1. Model requests tool call in response
2. UI prompts for approval (if required)
3. Manager routes to correct provider
4. Result added to conversation history
5. Generation continues with tool result
