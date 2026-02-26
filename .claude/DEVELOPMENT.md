# Development Guide - Atlas Go Implementation

## Quick Start

### Prerequisites

- Go 1.23 or later
- API key for at least one LLM provider (OpenAI, Mammoth.ai, etc.)

### Setup

```bash
cd atlas-go

# Initialize go modules
go mod download

# Run tests
go test ./...

# Build
go build -o atlas ./cmd/atlas

# Run
./atlas --help
```

### First Run

```bash
# Initialize configuration
./atlas config init

# Set API key
export OPENAI_API_KEY="your-key-here"

# Run an example
./atlas run "Create a simple REST API in Go"

# Check system health
./atlas doctor
```

## Development Workflow

### Adding a New Feature

1. **Create new file** in appropriate package (internal/llms, internal/agents, etc.)
2. **Implement interface** (Provider, Agent, Tool, etc.)
3. **Write tests** alongside code
4. **Update config** if needed (config/config.go)
5. **Document** in .claude/ARCHITECTURE.md and CLAUDE.md
6. **Test integration** with orchestrator

### Code Organization

- **internal/**: Private packages (not importable from outside)
- **cmd/**: Entry points (only main.go in atlas CLI)
- **pkg/**: Public packages (future SDK)

Follow these patterns:

```go
// Package documentation
package agents

import "context"

// Interface definition
type Agent interface {
  Name() string
  Run(ctx context.Context, input Input) (Output, error)
}

// Implementation
type MyAgent struct {
  // fields
}

// Constructor
func NewMyAgent() *MyAgent {
  return &MyAgent{}
}

// Methods
func (a *MyAgent) Name() string {
  return "my-agent"
}
```

## Configuration Development

### Adding New Config Options

1. Update struct in `internal/config/config.go`
2. Set defaults in `LoadConfig()`
3. Document in config.example.yaml
4. Update validation in `ValidateConfig()`

### Testing Configuration

```bash
# Create test config
cat > test-config.yaml << EOF
providers:
  test:
    type: openai
    base_url: https://api.openai.com/v1
    api_key: ${TEST_KEY}
    model: gpt-3.5-turbo
EOF

# Load with custom config
./atlas --config test-config.yaml run "test"
```

## Provider Development

### Creating a Custom Provider

1. Create `internal/llm/custom.go`
2. Implement Provider interface
3. Handle errors properly
4. Add token counting
5. Support streaming if possible

### Testing Providers

```bash
# Use doctor command to validate setup
./atlas doctor

# Test with models command
./atlas models

# Run with verbose logging for debugging
SLOG_LEVEL=debug ./atlas run "test"
```

## Agent Development

### Creating Custom Agents

1. Extend BaseAgent
2. Define clear system prompts
3. Parse structured responses
4. Handle error cases
5. Track tokens

### Testing Agents

Agents are orchestration-independent, test in isolation:

```go
// In test file
func TestMyAgent(t *testing.T) {
  mockProvider := NewMockProvider()
  agent := NewMyAgent("my-agent", mockProvider)
  
  input := agents.Input{
    Prompt: "test prompt",
  }
  
  output, err := agent.Run(context.Background(), input)
  if err != nil {
    t.Fatal(err)
  }
  
  if output.Result == "" {
    t.Error("expected result")
  }
}
```

## Debugging

### Enable Debug Logging

```bash
export SLOG_LEVEL=debug
./atlas run "your prompt"
```

### Trace Execution

Add logging to understand flow:

```go
slog.Info("checkpoint", "stage", "name", "data", variable)
slog.Debug("detailed info", "field", value)
slog.Warn("potential issue", "reason", explanation)
slog.Error("failure", "error", err)
```

### Mock Providers for Testing

```go
type MockProvider struct {
  responses map[string]string
}

func (m *MockProvider) Chat(ctx context.Context, req llm.ChatRequest) (llm.ChatResponse, error) {
  return llm.ChatResponse{
    Content: "mock response",
    Model: "mock",
  }, nil
}
```

## Testing

### Running Tests

```bash
# Run all tests
go test ./...

# Run specific package
go test ./internal/llm

# Run with verbose output
go test -v ./...

# Run with coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Writing Tests

```go
package agents_test

import (
  "context"
  "testing"
  "github.com/afeldman/atlas/internal/agents"
)

func TestPlannerAgent(t *testing.T) {
  // Setup
  mockProvider := NewMockProvider()
  agent := agents.NewPlannerAgent("test", mockProvider)
  
  // Execute
  input := agents.Input{
    Prompt: "Create a plan for building a REST API",
  }
  output, err := agent.Run(context.Background(), input)
  
  // Assert
  if err != nil {
    t.Fatalf("unexpected error: %v", err)
  }
  
  if output.Result == "" {
    t.Error("expected non-empty result")
  }
}
```

## Building & Deployment

### Build Binary

```bash
# Development build
go build ./cmd/atlas

# Optimized build
go build -ldflags="-s -w" ./cmd/atlas

# With version info
VERSION=$(git describe --tags --always)
go build -ldflags="-X main.Version=$VERSION" ./cmd/atlas
```

### Distribution

```bash
# Single binary
atlas run "your prompt"

# No external dependencies needed
ldd ./atlas  # Should show minimal system dependencies
```

## Troubleshooting

### Common Issues

**"provider not found"**
- Check config file exists and is valid YAML
- Verify ATLAS_* environment variables are set
- Run `atlas doctor` for diagnostics

**"API key invalid"**
- Verify API key in config or environment
- Check provider base_url is correct
- Test provider connectivity manually

**"timeout"**
- Increase timeout_seconds in agent config
- Check network connectivity
- Monitor LLM provider status

**"memory usage high"**
- Monitor goroutine count
- Check for goroutine leaks in streaming
- Limit max_parallel coders

## Performance Profiling

```bash
# CPU profile
go build -o atlas ./cmd/atlas
go tool pprof ./atlas cpu.prof

# Memory profile
go test -memprofile=mem.prof ./...
go tool pprof mem.prof
```

## Code Quality

### Linting

```bash
# Format code
go fmt ./...

# Run golangci-lint if available
golangci-lint run ./...
```

### Code Style

- Use `gofmt` formatting
- Follow Go naming conventions
- Document exported functions
- Use error wrapping (`%w`)
- Prefer explicit error handling

## Release Process

1. Update version in main.go
2. Update CHANGELOG.md
3. Create git tag: `git tag -a v1.0.0 -m "Release 1.0.0"`
4. Build cross-platform binaries
5. Create release notes
6. Push to remote: `git push origin v1.0.0`

## Resources

- [Go Language Docs](https://golang.org/doc/)
- [Cobra Command Framework](https://cobra.dev/)
- [Viper Config](https://github.com/spf13/viper)
- [OpenAI API Docs](https://platform.openai.com/docs)
