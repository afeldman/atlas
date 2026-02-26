# Atlas Go Implementation - Architecture Overview

## System Design

Atlas is a production-grade multi-agent AI orchestration system built with Go. The architecture emphasizes clean separation of concerns, extensibility, and parallel execution.

## Core Principles

1. **Provider Abstraction**: All LLM interactions go through a `Provider` interface, enabling support for OpenAI, Mammoth.ai, and other OpenAI-compatible APIs
2. **Agent Pattern**: Each agent is independent, can run in parallel, and implements the `Agent` interface
3. **Orchestration**: The `Orchestrator` coordinates multiple agents in a structured workflow
4. **Context Propagation**: Full Go context support for cancellation and timeout handling
5. **Tool System**: Pluggable tools (filesystem, terminal, git) with security controls

## Package Structure

### `internal/config`
**Responsibility**: Configuration management using Viper and YAML

- `Config`: Main configuration struct holding providers, agents, and tools configuration
- `ProviderConfig`: Single provider setup (type, base_url, api_key, model)
- `LoadConfig()`: Load from file or environment, with sensible defaults
- `SaveConfig()`: Persist configuration to YAML

**Design Decisions**:
- Uses Viper for environment variable binding (ATLAS_* prefix)
- Supports multiple config locations (~/.atlas/config.yaml preferred)
- Environment variable references in config (${VAR_NAME})

### `internal/llm`
**Responsibility**: LLM provider abstraction and OpenAI implementation

- `Provider` interface: defines Chat() and Stream() methods
- `ChatMessage`, `ChatRequest`, `ChatResponse`: data types
- `Chunk`: streaming response unit
- `OpenAIProvider`: implements Provider for OpenAI and compatible APIs

**Design Decisions**:
- Generic provider interface allows swapping implementations
- Supports both complete responses and streaming
- OpenAI provider works with Mammoth.ai via configurable base_url
- Proper token counting in responses

### `internal/agents`
**Responsibility**: Individual agent implementations

- `Agent` interface: Name(), Run(ctx, input)
- `PlannerAgent`: Decomposes problems into steps
- `CoderAgent`: Generates code solutions
- `ReviewerAgent`: Reviews code for quality
- `JudgeAgent`: Selects best solution
- `BaseAgent`: Shared agent functionality
- `Input`/`Output`: Structured agent communication

**Design Decisions**:
- Each agent has a specific role and system prompt
- Agents are stateless and context-aware
- Output includes reasoning, tokens used, and stop reason
- All agents operate independently and can be run in parallel

### `internal/orchestrator`
**Responsibility**: Multi-agent workflow coordination

- `Orchestrator`: Manages the full workflow
- `OrchestratorResult`: Structured results with execution details
- Workflow:
  1. Planner generates plan
  2. Multiple coders generate solutions in parallel
  3. Reviewer analyzes solutions
  4. Judge selects best solution

**Design Decisions**:
- Coders run in parallel with configurable semaphore
- Results are collected and formatted for next agent
- Full token tracking across all agents
- Error handling preserves partial results

### `internal/tools`
**Responsibility**: Tool system for agent actions

- `Tool` interface: Name(), Run(), IsEnabled()
- `FilesystemTool`: Secure filesystem access
- `TerminalTool`: Command execution with timeout/restrictions
- `GitTool`: Git operations
- `ToolManager`: Central tool registry

**Design Decisions**:
- Tools can be enabled/disabled via config
- AllowedPaths/AllowedCmds for security
- Separate tools for different capabilities
- Error handling returns errors gracefully

### `cmd/atlas`
**Responsibility**: CLI interface using Cobra

Commands:
- `run <prompt>`: Execute orchestrator
- `models`: List configured providers
- `config init`: Create default configuration
- `doctor`: System diagnostics

**Design Decisions**:
- Single binary distribution
- Config flag for custom paths
- Structured logging output
- Proper exit codes

## Execution Flow

```
User Input (prompt)
    ↓
[Config Loading] → Load providers, agents, tools from YAML/env
    ↓
[Provider Creation] → Instantiate OpenAI-compatible provider
    ↓
[Agent Creation] → Create planner, coders, reviewer, judge
    ↓
[Orchestrator.Run()]
    ├─ Planner.Run() → Strategy
    ├─ Coders.Run() (PARALLEL) → Solutions 1, 2, ...
    ├─ Reviewer.Run() → Critique
    └─ Judge.Run() → Final selection
    ↓
[Format & Output] → Display results with statistics
```

## Concurrency Model

- **Planner**: Single execution
- **Coders**: Multiple goroutines with semaphore (N=len(coderAgents))
- **Reviewer**: Single execution
- **Judge**: Single execution
- **Tool Execution**: Context-aware with timeouts

Each phase waits for completion before moving to the next (staged parallelism).

## Error Handling Strategy

- All errors propagate with context: `fmt.Errorf("operation failed: %w", err)`
- Partial failures log warnings but continue (e.g., review failures)
- Total failures return errors to CLI
- Tools return errors gracefully (displayed in output)

## Configuration File Format

```yaml
providers:
  primary:
    type: openai
    base_url: https://api.openai.com/v1
    api_key: ${OPENAI_API_KEY}
    model: gpt-4

agents:
  planner:
    provider: primary
    model: gpt-4
    timeout_seconds: 60
    max_retries: 2

tools:
  filesystem:
    enabled: false
    allowed_paths: ["/home/user/projects"]
  terminal:
    enabled: false
    max_exec_time_seconds: 300
  git:
    enabled: false
```

## Extension Points

### Adding a New Provider

1. Implement `Provider` interface in new file `internal/llm/my-provider.go`
2. Add provider type detection in main.go
3. Add to config validation
4. Document in Configuration.md

### Adding a New Agent

1. Implement `Agent` interface extending `BaseAgent`
2. Define system prompt and logic in `internal/agents/agents.go`
3. Add to orchestrator or create new workflow
4. Test with parallel execution

### Adding a New Tool

1. Implement `Tool` interface in `internal/tools/tools.go`
2. Add config options for tool
3. Register in ToolManager
4. Add security checks and error handling

## Performance Considerations

- **Token Tracking**: Monitor across all agents for cost estimation
- **Parallel Execution**: Coders run simultaneously using goroutines
- **Timeouts**: All LLM requests respect context deadlines
- **Streaming**: Support for streaming responses (not yet implemented in CLI output)
- **Connection Reuse**: Single HTTP client per provider with keep-alive

## Testing Strategy

- Unit tests for each provider implementation
- Integration tests for orchestrator workflow
- Mock providers for agent testing
- Configuration validation tests
- Tool security tests

## Production Deployment

1. Single binary: `go build ./cmd/atlas`
2. Configuration via environment: `ATLAS_PROVIDERS_PRIMARY_API_KEY`
3. Structured logging for monitoring
4. Exit codes for automation
5. Doctor command for health checks

## Future Enhancements

- [ ] Streaming output in CLI
- [ ] Web API server mode
- [ ] Database provider implementations
- [ ] Custom agent definitions
- [ ] Tool action feedback loops
- [ ] Cost tracking and budgeting
- [ ] Distributed execution
- [ ] Agent monitoring and tracing
