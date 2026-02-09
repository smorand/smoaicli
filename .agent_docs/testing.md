# Testing Strategy

## Test Types

### Unit Tests
- Location: `*_test.go` in same package
- Run: `make test`
- Coverage: `make coverage`

### E2E Tests
- Location: `test/e2e/`
- Build tag: `//go:build e2e`
- Run: `make e2e`

## Test Specifications

Based on the implementation plan, these are the key test specs:

### Foundation (TS-001 to TS-005)
- TS-001: Application starts successfully
- TS-002: CLI flags are parsed correctly
- TS-003: Configuration loads from file
- TS-004: Environment variables override config
- TS-005: Invalid config is rejected

### Inference (TS-034 to TS-038)
- TS-034: Model file loads correctly
- TS-035: Backend starts and becomes ready
- TS-036: Generate returns valid response
- TS-037: Streaming works correctly
- TS-038: Token counting is accurate

### Session (TS-010 to TS-013)
- TS-010: Session can be created
- TS-011: Session can be saved and loaded
- TS-012: Session list works
- TS-013: Session can be deleted

### Tools (TS-016 to TS-026)
- TS-016: MCP local provider works
- TS-017: Tool execution succeeds
- TS-018: Tool approval flow works
- TS-019: Auto-approve patterns work
- TS-024: MCP HTTP works
- TS-025: OAuth2 authentication works
- TS-022: Go plugins load (Unix)
- TS-023: Go plugins fail gracefully on Windows

## Running Tests

```bash
# All unit tests
make test

# Short tests only
make test-short

# With coverage
make coverage

# E2E tests (requires model)
make e2e

# All checks
make verify
```

## Mock Servers

Location: `test/mocks/`

For E2E testing, mock servers simulate:
- llama.cpp server responses
- MCP server interactions
