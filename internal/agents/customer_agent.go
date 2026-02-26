package agents

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/afeldman/atlas/internal/mcp"
)

// CustomerAgent - Validates and approves the solution
type CustomerAgent struct {
	mcpClient MCPClient
	model     string
}

// NewCustomerAgent creates a new Customer agent
func NewCustomerAgent(mcpClient MCPClient, model string) *CustomerAgent {
	return &CustomerAgent{
		mcpClient: mcpClient,
		model:     model,
	}
}

func (a *CustomerAgent) Name() string {
	return "Customer"
}

func (a *CustomerAgent) SystemPrompt() string {
	return `Du bist der Kunde, der die Lösung prüft.
Deine Aufgabe ist es:
1. Zu prüfen, ob die Lösung den ursprünglichen Wunsch erfüllt
2. Die Qualität zu bewerten
3. Mögliche Probleme zu identifizieren
4. Feedback zu geben
5. Zu akzeptieren oder Änderungen anzufordern

Sei konstruktiv, aber kritisch.
Format: Markdowntext mit approval, feedback, issues, improvement suggestions`
}

func (a *CustomerAgent) Run(ctx context.Context, input AgentInput) (AgentOutput, error) {
	slog.Info("Customer Agent starting")

	devOutput := input.PrevOutput["Developer"]
	if devOutput == "" {
		err := fmt.Errorf("missing Developer output")
		return AgentOutput{
			AgentName: a.Name(),
			Success:   false,
			Error:     "keine Implementierung vom Developer vorhanden",
		}, err
	}

	messages := []mcp.ChatMessage{
		{
			Role:    "system",
			Content: a.SystemPrompt(),
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Mein ursprünglicher Wunsch:
%s

Die Lösung vom Developer:
%s

Prüfe jetzt, ob diese Lösung meinem Wunsch entspricht und bewerte die Qualität.`, input.UserPrompt, devOutput),
		},
	}

	req := mcp.ChatRequest{
		Messages:    messages,
		Temperature: 0.6,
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

	slog.Info("Customer Agent completed", "tokens_used", resp.InputTokens+resp.OutputTokens)

	return AgentOutput{
		AgentName: a.Name(),
		Result:    resp.Content,
		Reasoning: "Lösung validiert und Feedback gegeben",
		Success:   true,
	}, nil
}
