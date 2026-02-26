package agents

import (
	"context"
	"testing"

	"github.com/afeldman/atlas/internal/mcp"
)

// MockMCPClient implementiert einen Mock für Tests
type MockMCPClient struct {
	ChatFunc func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error)
}

func (m *MockMCPClient) Chat(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
	return m.ChatFunc(ctx, req)
}

func (m *MockMCPClient) Stream(ctx context.Context, req mcp.ChatRequest) (<-chan mcp.Chunk, error) {
	chunks := make(chan mcp.Chunk)
	close(chunks)
	return chunks, nil
}

func (m *MockMCPClient) Health(ctx context.Context) error {
	return nil
}

func TestPOAgentName(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{}, nil
		},
	}

	agent := NewPOAgent(mockClient, "test-model")

	if agent.Name() != "ProductOwner" {
		t.Errorf("expected name ProductOwner, got %s", agent.Name())
	}
}

func TestDeveloperAgentName(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{}, nil
		},
	}

	agent := NewDeveloperAgent(mockClient, "test-model")

	if agent.Name() != "Developer" {
		t.Errorf("expected name Developer, got %s", agent.Name())
	}
}

func TestCustomerAgentName(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{}, nil
		},
	}

	agent := NewCustomerAgent(mockClient, "test-model")

	if agent.Name() != "Customer" {
		t.Errorf("expected name Customer, got %s", agent.Name())
	}
}

func TestPOAgentSystemPrompt(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{}, nil
		},
	}

	agent := NewPOAgent(mockClient, "test-model")
	prompt := agent.SystemPrompt()

	if prompt == "" {
		t.Errorf("expected non-empty system prompt")
	}

	if len(prompt) < 50 {
		t.Errorf("system prompt seems too short: %d chars", len(prompt))
	}
}

func TestPOAgentRun(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{
				Content:      "## Anforderungen\n1. REST API\n2. Auth",
				StopReason:   "end_turn",
				InputTokens:  100,
				OutputTokens: 150,
				Model:        "test-model",
			}, nil
		},
	}

	agent := NewPOAgent(mockClient, "test-model")

	input := AgentInput{
		UserPrompt: "Ich brauche eine REST API mit Authentication",
		Context:    "Für ein SaaS-Produkt",
	}

	output, err := agent.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !output.Success {
		t.Errorf("expected success=true, got %v", output.Success)
	}

	if output.AgentName != "ProductOwner" {
		t.Errorf("expected ProductOwner, got %s", output.AgentName)
	}

	if output.Result == "" {
		t.Errorf("expected non-empty result")
	}
}

func TestDeveloperAgentRun(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{
				Content:      "package main\n\nfunc HandleAPI() {\n  // Implementation\n}",
				StopReason:   "end_turn",
				InputTokens:  200,
				OutputTokens: 300,
				Model:        "test-model",
			}, nil
		},
	}

	agent := NewDeveloperAgent(mockClient, "test-model")

	input := AgentInput{
		UserPrompt: "Ich brauche eine REST API",
		PrevOutput: map[string]string{
			"ProductOwner": "## Anforderungen\n1. REST API\n2. Auth",
		},
	}

	output, err := agent.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !output.Success {
		t.Errorf("expected success=true")
	}

	if output.AgentName != "Developer" {
		t.Errorf("expected Developer, got %s", output.AgentName)
	}

	if output.Result == "" {
		t.Errorf("expected non-empty result")
	}
}

func TestDeveloperAgentMissingPO(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{}, nil
		},
	}

	agent := NewDeveloperAgent(mockClient, "test-model")

	input := AgentInput{
		UserPrompt: "Ich brauche eine REST API",
		PrevOutput: map[string]string{}, // Keine PO output
	}

	output, err := agent.Run(context.Background(), input)
	if err == nil {
		t.Errorf("expected error for missing PO output")
	}

	if output.Success {
		t.Errorf("expected success=false")
	}

	if output.Error == "" {
		t.Errorf("expected error message")
	}
}

func TestCustomerAgentRun(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{
				Content:      "✅ Approval: true\n- Feedback: Sieht gut aus\n- Suggestions: Mehr Dokumentation",
				StopReason:   "end_turn",
				InputTokens:  250,
				OutputTokens: 180,
				Model:        "test-model",
			}, nil
		},
	}

	agent := NewCustomerAgent(mockClient, "test-model")

	input := AgentInput{
		UserPrompt: "Ich brauche eine REST API",
		PrevOutput: map[string]string{
			"Developer": "package main\n\nfunc HandleAPI() {}",
		},
	}

	output, err := agent.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !output.Success {
		t.Errorf("expected success=true")
	}

	if output.AgentName != "Customer" {
		t.Errorf("expected Customer, got %s", output.AgentName)
	}

	if output.Result == "" {
		t.Errorf("expected non-empty result")
	}
}

func TestCustomerAgentMissingDeveloper(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{}, nil
		},
	}

	agent := NewCustomerAgent(mockClient, "test-model")

	input := AgentInput{
		UserPrompt: "Ich brauche eine REST API",
		PrevOutput: map[string]string{}, // Keine Developer output
	}

	output, err := agent.Run(context.Background(), input)
	if err == nil {
		t.Errorf("expected error for missing Developer output")
	}

	if output.Success {
		t.Errorf("expected success=false")
	}

	if output.Error == "" {
		t.Errorf("expected error message")
	}
}

func TestAgentChain(t *testing.T) {
	mockClient := &MockMCPClient{
		ChatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{
				Content:      "Test response from agent",
				StopReason:   "end_turn",
				InputTokens:  100,
				OutputTokens: 100,
				Model:        "test-model",
			}, nil
		},
	}

	poAgent := NewPOAgent(mockClient, "test-model")
	devAgent := NewDeveloperAgent(mockClient, "test-model")
	custAgent := NewCustomerAgent(mockClient, "test-model")

	ctx := context.Background()

	// PO Agent
	poOutput, err := poAgent.Run(ctx, AgentInput{
		UserPrompt: "REST API mit Auth",
		Context:    "SaaS",
	})
	if err != nil || !poOutput.Success {
		t.Fatalf("PO Agent failed: %v", err)
	}

	// Developer Agent
	devOutput, err := devAgent.Run(ctx, AgentInput{
		UserPrompt: "REST API mit Auth",
		PrevOutput: map[string]string{"ProductOwner": poOutput.Result},
	})
	if err != nil || !devOutput.Success {
		t.Fatalf("Developer Agent failed: %v", err)
	}

	// Customer Agent
	custOutput, err := custAgent.Run(ctx, AgentInput{
		UserPrompt: "REST API mit Auth",
		PrevOutput: map[string]string{"Developer": devOutput.Result},
	})
	if err != nil || !custOutput.Success {
		t.Fatalf("Customer Agent failed: %v", err)
	}

	// Alle sollten erfolgreich sein
	if !poOutput.Success || !devOutput.Success || !custOutput.Success {
		t.Errorf("Agent chain failed")
	}
}
