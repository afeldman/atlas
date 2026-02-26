package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// Chat sends a chat request via MCP
func (c *MCPClient) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	slog.Debug("mcp chat request", "server", c.serverURL, "messages", len(req.Messages), "max_tokens", req.MaxTokens)

	// Prepare MCP request
	params := ChatParams{
		Messages:     req.Messages,
		Temperature:  req.Temperature,
		MaxTokens:    req.MaxTokens,
		TopP:         req.TopP,
		FrequencyPen: req.FrequencyPen,
		PresencePen:  req.PresencePen,
	}

	mcpReq := MCPRequest{
		Method: "chat",
		Params: params,
	}

	// Marshal to JSON
	body, err := json.Marshal(mcpReq)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.serverURL+"/rpc", bytes.NewBuffer(body))
	if err != nil {
		return ChatResponse{}, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("failed to read response: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return ChatResponse{}, fmt.Errorf("mcp returned status %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse response
	var mcpResp MCPResponse
	if err := json.Unmarshal(respBody, &mcpResp); err != nil {
		return ChatResponse{}, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Check for errors
	if mcpResp.Error != nil {
		return ChatResponse{}, fmt.Errorf("mcp error %d: %s", mcpResp.Error.Code, mcpResp.Error.Message)
	}

	if mcpResp.Result == nil {
		return ChatResponse{}, fmt.Errorf("mcp returned empty result")
	}

	slog.Debug("mcp chat response", "stop_reason", mcpResp.Result.StopReason, "output_tokens", mcpResp.Result.OutputTokens)

	return *mcpResp.Result, nil
}

// Stream sends a chat request and streams the response
func (c *MCPClient) Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	chunks := make(chan Chunk, 100)

	// Stream the response in a goroutine
	go func() {
		defer close(chunks)

		resp, err := c.Chat(ctx, req)
		if err != nil {
			chunks <- Chunk{Error: err}
			return
		}

		// Stream the content character by character
		for _, ch := range resp.Content {
			select {
			case <-ctx.Done():
				chunks <- Chunk{Error: ctx.Err()}
				return
			case chunks <- Chunk{Content: string(ch)}:
			}
		}
	}()

	return chunks, nil
}
