package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAIProvider implements the Provider interface for OpenAI-compatible APIs.
type OpenAIProvider struct {
	name    string
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

// NewOpenAIProvider creates a new OpenAI-compatible provider.
func NewOpenAIProvider(name string, config Config) *OpenAIProvider {
	timeout := time.Duration(30) * time.Second
	if config.Timeout > 0 {
		timeout = time.Duration(config.Timeout) * time.Second
	}

	return &OpenAIProvider{
		name:    name,
		apiKey:  config.APIKey,
		baseURL: normalizeURL(config.BaseURL),
		model:   config.Model,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Name returns the provider name.
func (p *OpenAIProvider) Name() string {
	return p.name
}

// Chat sends a synchronous request to the LLM.
func (p *OpenAIProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	if req.Model == "" {
		req.Model = p.model
	}

	reqBody := map[string]interface{}{
		"model":       req.Model,
		"messages":    req.Messages,
		"temperature": req.Temperature,
	}

	if req.MaxTokens > 0 {
		reqBody["max_tokens"] = req.MaxTokens
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		return ChatResponse{}, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiKey))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return ChatResponse{}, fmt.Errorf("api error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return ChatResponse{}, fmt.Errorf("unmarshal response: %w", err)
	}

	content := extractContent(result)
	return ChatResponse{
		Content: content,
		Model:   req.Model,
		Tokens:  extractTokenUsage(result),
	}, nil
}

// Stream sends a streaming request to the LLM.
func (p *OpenAIProvider) Stream(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	if req.Model == "" {
		req.Model = p.model
	}

	req.Stream = true

	reqBody := map[string]interface{}{
		"model":       req.Model,
		"messages":    req.Messages,
		"temperature": req.Temperature,
		"stream":      true,
	}

	if req.MaxTokens > 0 {
		reqBody["max_tokens"] = req.MaxTokens
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		ch := make(chan Chunk, 1)
		ch <- Chunk{Error: fmt.Errorf("marshal request: %w", err)}
		close(ch)
		return ch, nil
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		ch := make(chan Chunk, 1)
		ch <- Chunk{Error: fmt.Errorf("create request: %w", err)}
		close(ch)
		return ch, nil
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.apiKey))
	httpReq.Header.Set("Content-Type", "application/json")

	ch := make(chan Chunk)

	go func() {
		defer close(ch)

		resp, err := p.client.Do(httpReq)
		if err != nil {
			ch <- Chunk{Error: fmt.Errorf("http request failed: %w", err)}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			ch <- Chunk{Error: fmt.Errorf("api error (status %d): %s", resp.StatusCode, string(body))}
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			dataStr := strings.TrimPrefix(line, "data: ")
			if dataStr == "[DONE]" {
				return
			}

			var event map[string]interface{}
			if err := json.Unmarshal([]byte(dataStr), &event); err != nil {
				continue
			}

			if choices, ok := event["choices"].([]interface{}); ok && len(choices) > 0 {
				choice := choices[0].(map[string]interface{})
				if delta, ok := choice["delta"].(map[string]interface{}); ok {
					if content, ok := delta["content"].(string); ok {
						ch <- Chunk{Content: content}
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			ch <- Chunk{Error: err}
		}
	}()

	return ch, nil
}

// Helper functions

func normalizeURL(baseURL string) string {
	if baseURL == "" {
		return "https://api.openai.com/v1"
	}
	return strings.TrimSuffix(baseURL, "/")
}

func extractContent(result map[string]interface{}) string {
	if choices, ok := result["choices"].([]interface{}); ok && len(choices) > 0 {
		choice := choices[0].(map[string]interface{})
		if message, ok := choice["message"].(map[string]interface{}); ok {
			if content, ok := message["content"].(string); ok {
				return content
			}
		}
	}
	return ""
}

func extractTokenUsage(result map[string]interface{}) TokenUsage {
	usage := TokenUsage{}
	if u, ok := result["usage"].(map[string]interface{}); ok {
		if inputTokens, ok := u["prompt_tokens"].(float64); ok {
			usage.InputTokens = int(inputTokens)
		}
		if outputTokens, ok := u["completion_tokens"].(float64); ok {
			usage.OutputTokens = int(outputTokens)
		}
	}
	return usage
}
