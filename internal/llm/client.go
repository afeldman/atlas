package llm

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"

    "github.com/spf13/viper"
)

type ChatMessage struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

type chatRequest struct {
    Model       string        `json:"model"`
    Messages    []ChatMessage `json:"messages"`
    Temperature float32       `json:"temperature,omitempty"`
    MaxTokens   int           `json:"max_tokens,omitempty"`
}

type chatChoice struct {
    Index   int         `json:"index"`
    Message ChatMessage `json:"message"`
}

type chatResponse struct {
    ID      string       `json:"id"`
    Object  string       `json:"object"`
    Created int64        `json:"created"`
    Model   string       `json:"model"`
    Choices []chatChoice `json:"choices"`
}

type Client struct {
    apiBase string
    apiKey  string
    model   string
    http    *http.Client
}

func NewClient() (*Client, error) {
    apiBase := viper.GetString("api_base")
    if apiBase == "" {
        apiBase = "https://api.mammouth.ai/v1"
    }

    apiKeyEnv := viper.GetString("api_key_env")
    if apiKeyEnv == "" {
        apiKeyEnv = "MAMMOUTH_API_KEY"
    }
    apiKey := os.Getenv(apiKeyEnv)
    if apiKey == "" {
        return nil, fmt.Errorf("missing API key in env var %s", apiKeyEnv)
    }

    model := viper.GetString("default_model")
    if model == "" {
        model = "claude-3.5-sonnet"
    }

    return &Client{
        apiBase: apiBase,
        apiKey:  apiKey,
        model:   model,
        http:    http.DefaultClient,
    }, nil
}

func (c *Client) Chat(messages []ChatMessage, temperature float32) (ChatMessage, error) {
    reqBody := chatRequest{
        Model:       c.model,
        Messages:    messages,
        Temperature: temperature,
    }

    buf := &bytes.Buffer{}
    if err := json.NewEncoder(buf).Encode(reqBody); err != nil {
        return ChatMessage{}, fmt.Errorf("encode request: %w", err)
    }

    url := c.apiBase + "/chat/completions"
    req, err := http.NewRequest(http.MethodPost, url, buf)
    if err != nil {
        return ChatMessage{}, fmt.Errorf("build request: %w", err)
    }

    req.Header.Set("Authorization", "Bearer "+c.apiKey)
    req.Header.Set("Content-Type", "application/json")

    resp, err := c.http.Do(req)
    if err != nil {
        return ChatMessage{}, fmt.Errorf("http error: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return ChatMessage{}, fmt.Errorf("API error: %s\n%s", resp.Status, string(body))
    }

    var cr chatResponse
    if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil {
        return ChatMessage{}, fmt.Errorf("decode response: %w", err)
    }

    if len(cr.Choices) == 0 {
        return ChatMessage{}, fmt.Errorf("no choices in response")
    }

    return cr.Choices[0].Message, nil
}
