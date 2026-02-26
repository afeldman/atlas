package llm

import (
	"context"
)

// ChatRequest represents a request to an LLM provider.
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float32   `json:"temperature,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

// Message represents a single message in a conversation.
type Message struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

// ChatResponse represents a response from an LLM provider.
type ChatResponse struct {
	Content string
	Model   string
	Tokens  TokenUsage
}

// TokenUsage tracks token consumption.
type TokenUsage struct {
	InputTokens  int
	OutputTokens int
}

// Chunk represents a streaming response chunk.
type Chunk struct {
	Content string
	Error   error
}

// Provider is the interface all LLM providers must implement.
type Provider interface {
	// Name returns the provider name.
	Name() string

	// Chat sends a request and returns a complete response.
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)

	// Stream sends a request and returns a channel of response chunks.
	Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error)
}

// Config holds provider configuration.
type Config struct {
	Type    string            `mapstructure:"type"`
	APIKey  string            `mapstructure:"api_key"`
	BaseURL string            `mapstructure:"base_url"`
	Model   string            `mapstructure:"model"`
	Timeout int               `mapstructure:"timeout"`
	Extra   map[string]string `mapstructure:"extra"`
}
