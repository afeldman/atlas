package agents

import (
	"context"

	"github.com/afeldman/atlas/internal/mcp"
)

// Agent interface defines the contract for all agents
type Agent interface {
	Name() string
	SystemPrompt() string
	Run(ctx context.Context, input AgentInput) (AgentOutput, error)
}

// AgentInput represents input to an agent
type AgentInput struct {
	UserPrompt string            // Original user request
	Context    string            // Additional context
	PrevOutput map[string]string // Output from previous agents
}

// AgentOutput represents output from an agent
type AgentOutput struct {
	AgentName string // Name of agent that produced this
	Result    string // Main output/solution
	Reasoning string // Explanation
	Success   bool   // Whether execution was successful
	Error     string // Error message if any
}

// MCPClient interface defines the MCP client contract
type MCPClient interface {
	Chat(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error)
	Stream(ctx context.Context, req mcp.ChatRequest) (<-chan mcp.Chunk, error)
	Health(ctx context.Context) error
}
