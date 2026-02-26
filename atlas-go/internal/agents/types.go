package agents

import (
	"context"

	"github.com/afeldman/atlas/internal/llm"
	"github.com/afeldman/atlas/internal/tools"
)

// Input represents the input to an agent.
type Input struct {
	Prompt      string
	Context     string
	Tools       []tools.Tool
	History     []llm.Message
	Temperature float32
}

// Output represents the output from an agent.
type Output struct {
	Content  string
	Metadata map[string]interface{}
}

// Agent is the interface all agents must implement.
type Agent interface {
	// Name returns the agent name.
	Name() string

	// Run executes the agent with the given input.
	Run(ctx context.Context, input Input) (Output, error)
}

// BaseAgent provides common functionality for agents.
type BaseAgent struct {
	name     string
	provider llm.Provider
	model    string
}

// NewBaseAgent creates a new base agent.
func NewBaseAgent(name string, provider llm.Provider, model string) *BaseAgent {
	return &BaseAgent{
		name:     name,
		provider: provider,
		model:    model,
	}
}

// Name returns the agent name.
func (ba *BaseAgent) Name() string {
	return ba.name
}

// buildMessages constructs the message list for an LLM request.
func (ba *BaseAgent) buildMessages(input Input, systemPrompt string) []llm.Message {
	messages := []llm.Message{}

	// Add system prompt
	if systemPrompt != "" {
		messages = append(messages, llm.Message{
			Role:    "system",
			Content: systemPrompt,
		})
	}

	// Add history
	messages = append(messages, input.History...)

	// Add main prompt
	messages = append(messages, llm.Message{
		Role:    "user",
		Content: input.Prompt,
	})

	return messages
}

// callProvider makes a request to the LLM provider.
func (ba *BaseAgent) callProvider(ctx context.Context, input Input, systemPrompt string) (string, error) {
	messages := ba.buildMessages(input, systemPrompt)

	temperature := float32(0.7)
	if input.Temperature > 0 {
		temperature = input.Temperature
	}

	req := llm.ChatRequest{
		Model:       ba.model,
		Messages:    messages,
		Temperature: temperature,
		MaxTokens:   2000,
	}

	resp, err := ba.provider.Chat(ctx, req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}
