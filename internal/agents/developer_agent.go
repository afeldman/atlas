package agents

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/afeldman/atlas/internal/mcp"
)

// DeveloperAgent - Implements the solution
type DeveloperAgent struct {
	mcpClient MCPClient
	model     string
}

// NewDeveloperAgent creates a new Developer agent
func NewDeveloperAgent(mcpClient MCPClient, model string) *DeveloperAgent {
	return &DeveloperAgent{
		mcpClient: mcpClient,
		model:     model,
	}
}

func (a *DeveloperAgent) Name() string {
	return "Developer"
}

func (a *DeveloperAgent) SystemPrompt() string {
	return `Du bist ein Senior Software Developer.
Deine Aufgabe ist es:
1. Die Anforderungen vom Product Owner umzusetzen
2. Sauberen, produktionsreifen Code zu schreiben
3. Best Practices einzuhalten
4. Dokumentation zu erstellen
5. Edge Cases zu berücksichtigen

Schreibe kompletten, ready-to-use Code.
Nutze moderne Best Practices und include Error Handling.`
}

func (a *DeveloperAgent) Run(ctx context.Context, input AgentInput) (AgentOutput, error) {
	slog.Info("Developer Agent starting")

	poOutput := input.PrevOutput["ProductOwner"]
	if poOutput == "" {
		err := fmt.Errorf("missing ProductOwner output")
		return AgentOutput{
			AgentName: a.Name(),
			Success:   false,
			Error:     "keine Anforderungen vom PO vorhanden",
		}, err
	}

	messages := []mcp.ChatMessage{
		{
			Role:    "system",
			Content: a.SystemPrompt(),
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Anforderungen vom Product Owner:
%s

Original Kundenwunsch:
%s

Implementiere diese Anforderungen jetzt.`, poOutput, input.UserPrompt),
		},
	}

	req := mcp.ChatRequest{
		Messages:    messages,
		Temperature: 0.5,
		MaxTokens:   4000,
	}

	resp, err := a.mcpClient.Chat(ctx, req)
	if err != nil {
		return AgentOutput{
			AgentName: a.Name(),
			Success:   false,
			Error:     err.Error(),
		}, err
	}

	slog.Info("Developer Agent completed", "tokens_used", resp.InputTokens+resp.OutputTokens)

	return AgentOutput{
		AgentName: a.Name(),
		Result:    resp.Content,
		Reasoning: "Anforderungen implementiert mit Best Practices",
		Success:   true,
	}, nil
}
