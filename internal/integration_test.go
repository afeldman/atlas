package internal_test

import (
	"context"
	"testing"

	"github.com/afeldman/atlas/internal/agents"
	"github.com/afeldman/atlas/internal/mcp"
	"github.com/afeldman/atlas/internal/orchestrator"
)

// MockMCPClient for integration tests
type MockMCPClient struct {
	chatFunc func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error)
}

func (m *MockMCPClient) Chat(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
	if m.chatFunc != nil {
		return m.chatFunc(ctx, req)
	}
	return mcp.ChatResponse{
		Content:      "Mock response",
		StopReason:   "stop",
		InputTokens:  10,
		OutputTokens: 20,
		Model:        "mock-model",
	}, nil
}

func (m *MockMCPClient) Stream(ctx context.Context, req mcp.ChatRequest) (<-chan mcp.Chunk, error) {
	return nil, nil
}

func (m *MockMCPClient) Health(ctx context.Context) error {
	return nil
}

// TestFullWorkflow tests the complete PO -> Developer -> Customer flow
func TestFullWorkflow(t *testing.T) {
	ctx := context.Background()

	// Create mock MCP client
	callCount := 0
	mockClient := &MockMCPClient{
		chatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			callCount++
			var content string

			// Return different responses based on which agent is calling
			if callCount == 1 {
				// PO response
				content = "# Requirements\n- User Story 1\n- User Story 2\n\n# Acceptance Criteria\n- Criterion 1"
			} else if callCount == 2 {
				// Developer response
				content = "```go\nfunc Implementation() {}\n```\n\nImplemented according to requirements."
			} else {
				// Customer response
				content = "# Review\n✅ Implementation looks good\n✅ Meets requirements"
			}

			return mcp.ChatResponse{
				Content:      content,
				StopReason:   "stop",
				InputTokens:  100,
				OutputTokens: 200,
				Model:        "mock-model",
			}, nil
		},
	}

	// Create agents
	poAgent := agents.NewPOAgent(mockClient, "mock-model")
	devAgent := agents.NewDeveloperAgent(mockClient, "mock-model")
	custAgent := agents.NewCustomerAgent(mockClient, "mock-model")

	// Create orchestrator
	orch := orchestrator.NewOrchestrator(poAgent, devAgent, custAgent)

	// Run workflow
	result, err := orch.Run(ctx, orchestrator.Request{
		UserRequest: "Create a user authentication system",
		Context:     "Web application with JWT tokens",
	})

	// Verify
	if err != nil {
		t.Fatalf("Workflow failed: %v", err)
	}

	if !result.Success {
		t.Error("Expected workflow to succeed")
	}

	if result.POOutput == "" {
		t.Error("Expected PO output to be populated")
	}

	if result.DeveloperCode == "" {
		t.Error("Expected Developer code to be populated")
	}

	if result.CustomerReview == "" {
		t.Error("Expected Customer review to be populated")
	}

	if callCount != 3 {
		t.Errorf("Expected 3 agent calls, got %d", callCount)
	}
}

// TestWorkflowWithError tests error handling in the workflow
func TestWorkflowWithError(t *testing.T) {
	ctx := context.Background()

	// Create mock client that fails on Developer
	callCount := 0
	mockClient := &MockMCPClient{
		chatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			callCount++
			if callCount == 1 {
				// PO succeeds
				return mcp.ChatResponse{
					Content:      "Requirements",
					StopReason:   "stop",
					InputTokens:  10,
					OutputTokens: 20,
					Model:        "mock",
				}, nil
			}
			// Developer fails
			return mcp.ChatResponse{}, nil // Empty response simulates failure
		},
	}

	poAgent := agents.NewPOAgent(mockClient, "mock")
	devAgent := agents.NewDeveloperAgent(mockClient, "mock")
	custAgent := agents.NewCustomerAgent(mockClient, "mock")

	orch := orchestrator.NewOrchestrator(poAgent, devAgent, custAgent)

	result, _ := orch.Run(ctx, orchestrator.Request{
		UserRequest: "Test task",
		Context:     "",
	})

	// Should have PO output but workflow fails
	if result.POOutput == "" {
		t.Error("Expected PO output even on failure")
	}

	if result.Success {
		t.Error("Expected workflow to fail")
	}

	// Developer didn't produce output, so Customer shouldn't run
	if callCount > 2 {
		t.Errorf("Expected at most 2 calls, got %d", callCount)
	}
}

// TestAgentDependencies tests that agents properly depend on each other
func TestAgentDependencies(t *testing.T) {
	ctx := context.Background()

	mockClient := &MockMCPClient{
		chatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{
				Content:      "Response",
				StopReason:   "stop",
				InputTokens:  10,
				OutputTokens: 20,
				Model:        "mock",
			}, nil
		},
	}

	// Developer without PO output should fail
	devAgent := agents.NewDeveloperAgent(mockClient, "mock")
	output, err := devAgent.Run(ctx, agents.AgentInput{
		UserPrompt: "Test",
		Context:    "",
		PrevOutput: make(map[string]string), // Empty - no PO output
	})

	if err == nil || output.Success {
		t.Error("Developer should fail without PO output")
	}

	// Customer without Developer output should fail
	custAgent := agents.NewCustomerAgent(mockClient, "mock")
	output, err = custAgent.Run(ctx, agents.AgentInput{
		UserPrompt: "Test",
		Context:    "",
		PrevOutput: make(map[string]string), // Empty - no Developer output
	})

	if err == nil || output.Success {
		t.Error("Customer should fail without Developer output")
	}
}

// TestConcurrentAgentExecution tests that the system handles concurrent requests
func TestConcurrentAgentExecution(t *testing.T) {
	ctx := context.Background()

	mockClient := &MockMCPClient{
		chatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			return mcp.ChatResponse{
				Content:      "Response",
				StopReason:   "stop",
				InputTokens:  10,
				OutputTokens: 20,
				Model:        "mock",
			}, nil
		},
	}

	poAgent := agents.NewPOAgent(mockClient, "mock")

	// Run multiple concurrent requests
	done := make(chan bool, 3)

	for i := 0; i < 3; i++ {
		go func(id int) {
			_, err := poAgent.Run(ctx, agents.AgentInput{
				UserPrompt: "Test request",
				Context:    "",
				PrevOutput: make(map[string]string),
			})
			if err != nil {
				t.Errorf("Concurrent request %d failed: %v", id, err)
			}
			done <- true
		}(i)
	}

	// Wait for all to complete
	for i := 0; i < 3; i++ {
		<-done
	}
}

// TestTokenCounting tests that token usage is properly tracked
func TestTokenCounting(t *testing.T) {
	ctx := context.Background()

	totalInputTokens := 0
	totalOutputTokens := 0

	mockClient := &MockMCPClient{
		chatFunc: func(ctx context.Context, req mcp.ChatRequest) (mcp.ChatResponse, error) {
			inputTokens := int32(100)
			outputTokens := int32(200)
			totalInputTokens += int(inputTokens)
			totalOutputTokens += int(outputTokens)

			return mcp.ChatResponse{
				Content:      "Response",
				StopReason:   "stop",
				InputTokens:  inputTokens,
				OutputTokens: outputTokens,
				Model:        "mock",
			}, nil
		},
	}

	poAgent := agents.NewPOAgent(mockClient, "mock")
	devAgent := agents.NewDeveloperAgent(mockClient, "mock")
	custAgent := agents.NewCustomerAgent(mockClient, "mock")

	orch := orchestrator.NewOrchestrator(poAgent, devAgent, custAgent)

	_, err := orch.Run(ctx, orchestrator.Request{
		UserRequest: "Test",
		Context:     "",
	})

	if err != nil {
		t.Fatalf("Workflow failed: %v", err)
	}

	// Should have 3 agent calls
	expectedInput := 300  // 100 * 3
	expectedOutput := 600 // 200 * 3

	if totalInputTokens != expectedInput {
		t.Errorf("Expected %d input tokens, got %d", expectedInput, totalInputTokens)
	}

	if totalOutputTokens != expectedOutput {
		t.Errorf("Expected %d output tokens, got %d", expectedOutput, totalOutputTokens)
	}
}
