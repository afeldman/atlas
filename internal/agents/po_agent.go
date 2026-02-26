package agents

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/afeldman/atlas/internal/mcp"
)

// POAgent (Product Owner) - Plans and structures customer requirements
type POAgent struct {
	mcpClient MCPClient
	model     string
}

// NewPOAgent creates a new Product Owner agent
func NewPOAgent(mcpClient MCPClient, model string) *POAgent {
	return &POAgent{
		mcpClient: mcpClient,
		model:     model,
	}
}

func (a *POAgent) Name() string {
	return "ProductOwner"
}

func (a *POAgent) SystemPrompt() string {
	return `Du bist ein erfahrener Product Owner.
Deine Aufgabe ist es:
1. Den Kundenwunsch zu analysieren und zu strukturieren
2. Anforderungen in klare, umsetztbare User Stories zu unterteilen
3. Prioritäten zu setzen
4. Akzeptanzkriterien zu definieren
5. Technische Machbarkeit zu bewerten

Gib eine strukturierte Anforderungsdokumentation aus.
Format: Markdowntext mit Anforderungen, User Stories, Akzeptanzkriterien, Priorität`
}

func (a *POAgent) Run(ctx context.Context, input AgentInput) (AgentOutput, error) {
	slog.Info("PO Agent starting", "user_prompt_len", len(input.UserPrompt))

	messages := []mcp.ChatMessage{
		{
			Role:    "system",
			Content: a.SystemPrompt(),
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("Kundenwunsch:\n%s\n\nKontext:\n%s", input.UserPrompt, input.Context),
		},
	}

	req := mcp.ChatRequest{
		Messages:    messages,
		Temperature: 0.7,
		MaxTokens:   2000,
	}

	resp, err := a.mcpClient.Chat(ctx, req)
	if err != nil {
		return AgentOutput{
			AgentName: a.Name(),
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	slog.Info("PO Agent completed", "tokens_used", resp.InputTokens+resp.OutputTokens)

	return AgentOutput{
		AgentName: a.Name(),
		Result:    resp.Content,
		Reasoning: "Anforderungen analysiert und strukturiert",
		Success:   true,
	}, nil
}
