package mcp

import (
	"fmt"
)

// ChatMessage represents a message in the conversation
type ChatMessage struct {
	Role    string `json:"role"` // "user", "assistant", "system"
	Content string `json:"content"`
}

// ChatRequest is the request to an MCP LLM provider
type ChatRequest struct {
	Messages     []ChatMessage
	Temperature  float32
	MaxTokens    int32
	TopP         float32
	FrequencyPen float32
	PresencePen  float32
}

// ChatResponse is the response from an MCP provider
type ChatResponse struct {
	Content      string `json:"content"`
	StopReason   string `json:"stop_reason"`
	InputTokens  int32  `json:"input_tokens"`
	OutputTokens int32  `json:"output_tokens"`
	Model        string `json:"model"`
}

// Chunk represents a streamed response chunk
type Chunk struct {
	Content string
	Error   error
}

// MCPRequest represents a request to the MCP server
type MCPRequest struct {
	Method string      `json:"method"`
	Params interface{} `json:"params"`
}

// MCPResponse represents a response from the MCP server
type MCPResponse struct {
	Result *ChatResponse `json:"result"`
	Error  *MCPError     `json:"error"`
}

// MCPError represents an error from the MCP server
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *MCPError) Error() string {
	return fmt.Sprintf("mcp error %d: %s", e.Code, e.Message)
}

// ChatParams represents parameters for chat method
type ChatParams struct {
	Messages     []ChatMessage `json:"messages"`
	Temperature  float32       `json:"temperature,omitempty"`
	MaxTokens    int32         `json:"max_tokens,omitempty"`
	TopP         float32       `json:"top_p,omitempty"`
	FrequencyPen float32       `json:"frequency_penalty,omitempty"`
	PresencePen  float32       `json:"presence_penalty,omitempty"`
}
