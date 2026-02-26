package orchestrator

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/afeldman/atlas/internal/agents"
)

// Orchestrator coordinates the standard agent workflow: PO -> Developer -> Customer
type Orchestrator struct {
	poAgent        agents.Agent
	developerAgent agents.Agent
	customerAgent  agents.Agent
}

// NewOrchestrator creates a new orchestrator with standard agents
func NewOrchestrator(
	poAgent agents.Agent,
	developerAgent agents.Agent,
	customerAgent agents.Agent,
) *Orchestrator {
	return &Orchestrator{
		poAgent:        poAgent,
		developerAgent: developerAgent,
		customerAgent:  customerAgent,
	}
}

// Run executes the standard PO -> Developer -> Customer workflow
func (o *Orchestrator) Run(ctx context.Context, req Request) (Result, error) {
	result := Result{
		Success: false,
	}

	slog.Info("orchestrator starting workflow", "user_request", req.UserRequest)

	// Step 1: Product Owner analyzes and structures requirements
	slog.Info("step 1: product owner analysis")

	poInput := agents.AgentInput{
		UserPrompt: req.UserRequest,
		Context:    req.Context,
		PrevOutput: make(map[string]string),
	}

	poOutput, err := o.poAgent.Run(ctx, poInput)
	if err != nil || !poOutput.Success {
		slog.Error("PO Agent failed", "error", err)
		return result, fmt.Errorf("PO Agent failed: %w", err)
	}

	result.POOutput = poOutput.Result
	slog.Info("PO analysis complete", "result_len", len(poOutput.Result))

	// Step 2: Developer implements based on PO requirements
	slog.Info("step 2: developer implementation")

	devInput := agents.AgentInput{
		UserPrompt: req.UserRequest,
		Context:    req.Context,
		PrevOutput: map[string]string{
			"ProductOwner": poOutput.Result,
		},
	}

	devOutput, err := o.developerAgent.Run(ctx, devInput)
	if err != nil || !devOutput.Success {
		slog.Error("Developer Agent failed", "error", err)
		return result, fmt.Errorf("Developer Agent failed: %w", err)
	}

	result.DeveloperCode = devOutput.Result
	slog.Info("Developer implementation complete", "result_len", len(devOutput.Result))

	// Step 3: Customer validates the solution
	slog.Info("step 3: customer review")

	custInput := agents.AgentInput{
		UserPrompt: req.UserRequest,
		Context:    req.Context,
		PrevOutput: map[string]string{
			"Developer": devOutput.Result,
		},
	}

	custOutput, err := o.customerAgent.Run(ctx, custInput)
	if err != nil || !custOutput.Success {
		slog.Error("Customer Agent failed", "error", err)
		return result, fmt.Errorf("Customer Agent failed: %w", err)
	}

	result.CustomerReview = custOutput.Result
	result.Success = true

	slog.Info("orchestrator workflow complete", "success", result.Success)

	return result, nil
}
