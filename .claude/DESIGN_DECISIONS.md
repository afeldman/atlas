# Design Decisions - Atlas Go Implementation

## Why Go?

- **Performance**: Compiled binary, fast execution, minimal resource footprint
- **Concurrency**: Goroutines make parallel agent execution trivial
- **Deployment**: Single binary, no runtime dependencies
- **Standardization**: Built-in HTTP, JSON, context handling
- **Maintenance**: Clear, readable code with strong typing

## Architecture Choices

### 1. Provider Interface Pattern

**Decision**: Abstract LLM access through a `Provider` interface

**Rationale**:
- Enables testing with mock providers
- Supports multiple LLM sources (OpenAI, Mammoth.ai, local models)
- Easy to add new providers without changing agent code

```go
type Provider interface {
    Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
    Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error)
}
```

**Alternative Considered**: Direct OpenAI API calls → Would create tight coupling, harder to test

---

### 2. Agent Interface Design

**Decision**: Simple `Agent` interface with `Input`/`Output` types

**Rationale**:
- Agents are independent and composable
- Easy to parallelize (no shared state)
- Clear data flow between agents
- Extensible for custom agents

```go
type Agent interface {
    Name() string
    Run(ctx context.Context, input Input) (Output, error)
}
```

**Alternative Considered**: Callback-based agents → More complex, harder to reason about

---

### 3. Orchestrator Pattern (Staged Parallelism)

**Decision**: Sequential stages where coders run in parallel (planner → coders || → reviewer → judge)

**Rationale**:
- Clear logical flow (planning before execution)
- Results from prior stages available for next stage
- Parallelism where it matters most (code generation)
- Easier debugging and reasoning

```
Stage 1: Planner (1 goroutine)
         ↓
Stage 2: Coders (N goroutines) ← PARALLEL
         ↓
Stage 3: Reviewer (1 goroutine)
         ↓
Stage 4: Judge (1 goroutine)
```

**Alternative Considered**: Full DAG execution → Overkill for current workflow, adds complexity

---

### 4. Configuration Management with Viper

**Decision**: YAML config + environment variable override via Viper

**Rationale**:
- Human-readable YAML format
- Environment variable support for secrets
- Multiple config locations support
- Community-standard solution

```yaml
providers:
  openai:
    type: openai
    base_url: https://api.openai.com/v1
    api_key: ${OPENAI_API_KEY}  # Secure, via env
    model: gpt-4
```

**Alternative Considered**: Only environment variables → Harder for complex configs; Only hardcoded → Not flexible

---

### 5. Context Propagation Strategy

**Decision**: Pass context.Context through all function calls for cancellation and timeouts

**Rationale**:
- Go idiom for resource management
- Automatic cleanup on cancellation
- Timeout support at any point
- Proper goroutine lifecycle

```go
func (a *Agent) Run(ctx context.Context, input Input) (Output, error) {
    // ctx can be cancelled by caller
    // ctx can have timeout deadlines
    // goroutines respect ctx.Done()
}
```

---

### 6. Error Handling Approach

**Decision**: Error wrapping with `fmt.Errorf(..., %w, err)` throughout

**Rationale**:
- Clear error chains for debugging
- Can inspect root causes with `errors.Unwrap()`
- Follows Go conventions
- Better for monitoring/logging

```go
if err := someCall(); err != nil {
    return fmt.Errorf("operation failed: %w", err)  // Not OK: fmt.Errorf("operation failed: %v", err)
}
```

---

### 7. Concurrency Control with Semaphore

**Decision**: Use buffered channel as semaphore for limiting parallel coders

**Rationale**:
- Simple, idiomatic Go pattern
- No external dependencies
- Easy to understand and debug
- Prevents resource exhaustion

```go
semaphore := make(chan struct{}, maxParallel)
for i, agent := range agents {
    go func() {
        semaphore <- struct{}{}      // Acquire
        defer func() { <-semaphore } // Release
        agent.Run(ctx, input)
    }()
}
```

**Alternative Considered**: sync.Semaphore (Go 1.22+) → Less compatible, same functionality

---

### 8. Structured Logging

**Decision**: Use Go 1.21+ `log/slog` package for structured logging

**Rationale**:
- Built-in, no external dependencies
- Structured output (JSON-compatible)
- Level-based filtering
- Performance optimized

```go
slog.Info("operation complete", "duration", elapsed, "tokens", used)
```

---

### 9. Tool System Architecture

**Decision**: Registry pattern with enable/disable flags and security checks

**Rationale**:
- Flexible tool addition
- Security controls (allowed paths, commands)
- Central management
- Can scale to many tools

```go
type Tool interface {
    Name() string
    Run(ctx context.Context, input string) (string, error)
    IsEnabled() bool
}
```

**Alternative Considered**: Direct tool calls → No security, no flexibility

---

### 10. CLI Framework Choice: Cobra

**Decision**: Use Cobra for command-line interface

**Rationale**:
- Industry standard (used by Kubernetes, Hugo, etc.)
- Subcommand support (run, models, config, doctor)
- Flag parsing
- Help generation
- Consistent with other tools

```bash
atlas run "create REST API"
atlas models
atlas config init
atlas doctor
```

---

## Data Flow Decisions

### Message Format in Agents

**Decision**: Use OpenAI-style ChatMessage format internally

```go
type ChatMessage struct {
    Role    string  // "user", "assistant", "system"
    Content string
}
```

**Rationale**:
- Standard format across providers
- Easy to extend with future features (tool_use, etc.)
- Maps directly to OpenAI API
- LLMs understand this format

---

### Result Aggregation

**Decision**: Store results as strings in arrays, not structured objects

**Rationale for coders**:
- Agent outputs vary (code, explanation, metadata)
- String allows flexibility
- Can format as needed for reviewer
- Simpler than custom types

**Alternative**: Structured CodeSolution objects → Too rigid, harder to extend

---

## Performance Decisions

### No Local Caching

**Decision**: Don't cache LLM responses in current implementation

**Rationale**:
- Keeps code simple
- Each run should be fresh (for consistency)
- Can add Redis/DB caching later

---

### Streaming Support

**Decision**: Implement streaming in provider layer, not yet exposed in CLI

**Rationale**:
- Enables future streaming output
- Keeps base implementation clean
- Can add CLI streaming later
- Foundation for web API

---

## Security Decisions

### Tool Restrictions

**Decision**: Each tool can be disabled and configured with allowed paths/commands

**Rationale**:
- Prevent accidental file access
- Block dangerous commands
- Run in restricted environments
- Can be safely exposed to untrusted prompts (with care)

---

### API Key Handling

**Decision**: Keys stored as environment variables, not in code

**Rationale**:
- Follow security best practices
- Can use credential managers
- Safe for version control
- Works in CI/CD pipelines

---

## Extensibility Decisions

### Package Organization

**Decision**: Use `internal/` for unexported packages, plan for `pkg/` for SDK

**Rationale**:
- Currently focused on CLI
- Can extract SDK later without breaking internals
- Follows Go project conventions

---

### Agent System

**Decision**: BaseAgent + specific implementations

**Rationale**:
- Share common functionality
- Easy to create custom agents
- Consistent interface

---

## Testing Decisions

### Mock Providers

**Decision**: Use interface-based mocks for testing

**Rationale**:
- No external dependencies needed
- Fast testing
- Can simulate failures
- Good for CI/CD

---

## Future-Proofing

### Planned Extensions

1. **Web API**: Add HTTP server alongside CLI
2. **Streaming**: Expose in CLI output
3. **Plugins**: Custom agent/tool plugins
4. **Monitoring**: Trace/metrics export
5. **Persistence**: Store results, enable audit trails
6. **Database**: Tool for database operations
7. **Multi-turn**: Conversation history support
