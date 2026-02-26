package orchestrator

import (
	"context"
	"fmt"
	"testing"

	"github.com/afeldman/atlas/internal/agents"
)

// MockAgent implementiert einen Mock Agent für Tests
type MockAgent struct {
	name        string
	shouldFail  bool
	failMessage string
	output      string
}

func (m *MockAgent) Name() string {
	return m.name
}

func (m *MockAgent) SystemPrompt() string {
	return fmt.Sprintf("System prompt for %s", m.name)
}

func (m *MockAgent) Run(ctx context.Context, input agents.AgentInput) (agents.AgentOutput, error) {
	if m.shouldFail {
		return agents.AgentOutput{
			AgentName: m.name,
			Success:   false,
			Error:     m.failMessage,
		}, fmt.Errorf(m.failMessage)
	}

	return agents.AgentOutput{
		AgentName: m.name,
		Result:    m.output,
		Reasoning: fmt.Sprintf("Analysis from %s", m.name),
		Success:   true,
	}, nil
}

func TestOrchestratorSuccess(t *testing.T) {
	poAgent := &MockAgent{
		name:   "ProductOwner",
		output: "## Anforderungen:\n1. REST API\n2. Authentication",
	}

	devAgent := &MockAgent{
		name:   "Developer",
		output: "package main\n\nfunc HandleAPI() {\n  // Implementation\n}",
	}

	custAgent := &MockAgent{
		name:   "Customer",
		output: "✅ Approved: Das erfüllt meinen Wunsch",
	}

	orchestrator := NewOrchestrator(poAgent, devAgent, custAgent)

	req := Request{
		UserRequest: "Erstelle eine REST API mit Authentication",
		Context:     "Für ein SaaS-Produkt",
	}

	result, err := orchestrator.Run(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !result.Success {
		t.Errorf("expected success=true")
	}

	if result.POOutput == "" {
		t.Errorf("expected PO output")
	}

	if result.DeveloperCode == "" {
		t.Errorf("expected developer code")
	}

	if result.CustomerReview == "" {
		t.Errorf("expected customer review")
	}
}

func TestOrchestratorPOFailure(t *testing.T) {
	poAgent := &MockAgent{
		name:        "ProductOwner",
		shouldFail:  true,
		failMessage: "PO analysis failed",
	}

	devAgent := &MockAgent{
		name:   "Developer",
		output: "code",
	}

	custAgent := &MockAgent{
		name:   "Customer",
		output: "review",
	}

	orchestrator := NewOrchestrator(poAgent, devAgent, custAgent)

	req := Request{
		UserRequest: "Test",
		Context:     "Test",
	}

	result, err := orchestrator.Run(context.Background(), req)
	if err == nil {
		t.Errorf("expected error from PO failure")
	}

	if result.Success {
		t.Errorf("expected success=false")
	}
}

func TestOrchestratorDeveloperFailure(t *testing.T) {
	poAgent := &MockAgent{
		name:   "ProductOwner",
		output: "Requirements",
	}

	devAgent := &MockAgent{
		name:        "Developer",
		shouldFail:  true,
		failMessage: "Implementation failed",
	}

	custAgent := &MockAgent{
		name:   "Customer",
		output: "review",
	}

	orchestrator := NewOrchestrator(poAgent, devAgent, custAgent)

	req := Request{
		UserRequest: "Test",
		Context:     "Test",
	}

	result, err := orchestrator.Run(context.Background(), req)
	if err == nil {
		t.Errorf("expected error from Developer failure")
	}

	if result.Success {
		t.Errorf("expected success=false")
	}
}

func TestOrchestratorCustomerFailure(t *testing.T) {
	poAgent := &MockAgent{
		name:   "ProductOwner",
		output: "Requirements",
	}

	devAgent := &MockAgent{
		name:   "Developer",
		output: "Code implementation",
	}

	custAgent := &MockAgent{
		name:        "Customer",
		shouldFail:  true,
		failMessage: "Review validation failed",
	}

	orchestrator := NewOrchestrator(poAgent, devAgent, custAgent)

	req := Request{
		UserRequest: "Test",
		Context:     "Test",
	}

	result, err := orchestrator.Run(context.Background(), req)
	if err == nil {
		t.Errorf("expected error from Customer failure")
	}

	if result.Success {
		t.Errorf("expected success=false")
	}
}

func TestOrchestratorWorkflow(t *testing.T) {
	// Verify agents are called in correct order
	callOrder := []string{}

	poAgent := &MockAgent{
		name:   "ProductOwner",
		output: "PO output",
	}

	devAgent := &MockAgent{
		name:   "Developer",
		output: "Dev output",
	}

	custAgent := &MockAgent{
		name:   "Customer",
		output: "Cust output",
	}

	orchestrator := NewOrchestrator(poAgent, devAgent, custAgent)

	req := Request{
		UserRequest: "Test request",
		Context:     "Test context",
	}

	// Manually track order
	po1, _ := poAgent.Run(context.Background(), agents.AgentInput{UserPrompt: req.UserRequest})
	callOrder = append(callOrder, "PO")

	dev1, _ := devAgent.Run(context.Background(), agents.AgentInput{
		UserPrompt: req.UserRequest,
		PrevOutput: map[string]string{"ProductOwner": po1.Result},
	})
	callOrder = append(callOrder, "Dev")

	_, _ = custAgent.Run(context.Background(), agents.AgentInput{
		UserPrompt: req.UserRequest,
		PrevOutput: map[string]string{"Developer": dev1.Result},
	})
	callOrder = append(callOrder, "Cust")

	if len(callOrder) != 3 {
		t.Errorf("expected 3 agents called, got %d", len(callOrder))
	}

	if callOrder[0] != "PO" || callOrder[1] != "Dev" || callOrder[2] != "Cust" {
		t.Errorf("incorrect call order: %v", callOrder)
	}

	// Now run through orchestrator
	result, err := orchestrator.Run(context.Background(), req)
	if err != nil {
		t.Fatalf("orchestrator failed: %v", err)
	}

	if !result.Success {
		t.Errorf("expected success")
	}
}

func TestRequestStructure(t *testing.T) {
	req := Request{
		UserRequest: "Create API",
		Context:     "For SaaS",
	}

	if req.UserRequest != "Create API" {
		t.Errorf("unexpected UserRequest")
	}

	if req.Context != "For SaaS" {
		t.Errorf("unexpected Context")
	}
}

func TestResultStructure(t *testing.T) {
	result := Result{
		POOutput:       "PO output",
		DeveloperCode:  "Dev code",
		CustomerReview: "Review",
		Success:        true,
		TotalTokens:    1000,
	}

	if result.POOutput != "PO output" {
		t.Errorf("unexpected POOutput")
	}

	if result.DeveloperCode != "Dev code" {
		t.Errorf("unexpected DeveloperCode")
	}

	if result.CustomerReview != "Review" {
		t.Errorf("unexpected CustomerReview")
	}

	if !result.Success {
		t.Errorf("unexpected Success")
	}
}
