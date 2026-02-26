package manager

import (
	"context"
	"fmt"
	"time"

	"github.com/afeldman/atlas/internal/agents"
	"github.com/afeldman/atlas/internal/orchestrator"
)

// OrchestratorWithAgentDoc wraps the orchestrator and manages agent.md documentation
type OrchestratorWithAgentDoc struct {
	orchestrator *orchestrator.Orchestrator
	docManager   *AgentDocManager
}

// NewOrchestratorWithAgentDoc creates orchestrator that auto-updates agent.md
func NewOrchestratorWithAgentDoc(
	poAgent agents.Agent,
	devAgent agents.Agent,
	custAgent agents.Agent,
	docFilePath string,
) (*OrchestratorWithAgentDoc, error) {
	// Create orchestrator
	orch := orchestrator.NewOrchestrator(poAgent, devAgent, custAgent)

	// Create document manager
	mgr := NewAgentDocManager(docFilePath)
	if err := mgr.Load(); err != nil {
		return nil, fmt.Errorf("failed to load agent.md: %w", err)
	}

	// Initialize if empty
	if len(mgr.GetDoc().Agents) == 0 {
		if err := mgr.InitializeWithAtlasDefaults(); err != nil {
			return nil, fmt.Errorf("failed to initialize defaults: %w", err)
		}
		if err := mgr.Save(); err != nil {
			return nil, fmt.Errorf("failed to save agent.md: %w", err)
		}
	}

	return &OrchestratorWithAgentDoc{
		orchestrator: orch,
		docManager:   mgr,
	}, nil
}

// Run executes the workflow and updates agent.md
func (o *OrchestratorWithAgentDoc) Run(ctx context.Context, req orchestrator.Request) (orchestrator.Result, error) {
	doc := o.docManager.GetDoc()

	// Find the next iteration number
	iteration := doc.CurrentProgress.Iteration + 1
	doc.UpdateProgress(iteration, 0, "", "in-progress")

	// Run the orchestrator
	result, err := o.orchestrator.Run(ctx, req)

	if err != nil {
		doc.UpdateProgress(iteration, 0, "", "failed")
		o.docManager.Save()
		return result, err
	}

	// Update documentation with results
	if len(doc.WorkflowSteps) > 0 {
		// Step 1: PO
		if len(doc.WorkflowSteps) > 0 {
			doc.WorkflowSteps[0].Status = "completed"
			doc.WorkflowSteps[0].Output = result.POOutput
		}
		// Step 2: Developer
		if len(doc.WorkflowSteps) > 1 {
			doc.WorkflowSteps[1].Status = "completed"
			doc.WorkflowSteps[1].Output = result.DeveloperCode
		}
		// Step 3: Customer
		if len(doc.WorkflowSteps) > 2 {
			doc.WorkflowSteps[2].Status = "completed"
			doc.WorkflowSteps[2].Output = result.CustomerReview
		}
	}

	// Record key insights as learnings
	doc.AddLearning(
		"ProductOwner",
		"Requirements Analysis Complete",
		fmt.Sprintf("Analyzed user request and generated requirements document"),
		"Provides structured input for Developer agent",
	)

	doc.AddLearning(
		"Developer",
		"Implementation Complete",
		fmt.Sprintf("Implemented solution based on PO requirements"),
		"Provides code for Customer validation",
	)

	doc.AddLearning(
		"Customer",
		"Validation Complete",
		fmt.Sprintf("Validated solution against original request"),
		"Final approval and feedback",
	)

	doc.UpdateProgress(iteration, len(doc.WorkflowSteps), "Customer", "completed")

	// Save updated documentation
	if err := o.docManager.Save(); err != nil {
		fmt.Printf("Warning: failed to save agent.md: %v\n", err)
	}

	return result, nil
}

// GetDocManager returns the document manager
func (o *OrchestratorWithAgentDoc) GetDocManager() *AgentDocManager {
	return o.docManager
}

// RecordQualityCheckResult records a quality check result
func (o *OrchestratorWithAgentDoc) RecordQualityCheckResult(checkName string, passed bool, output string) error {
	doc := o.docManager.GetDoc()

	for i, check := range doc.QualityChecks {
		if check.Name == checkName {
			if passed {
				doc.QualityChecks[i].Status = "passed"
			} else {
				doc.QualityChecks[i].Status = "failed"
			}
			doc.QualityChecks[i].Output = output
			doc.LastUpdatedAt = time.Now()
			return o.docManager.Save()
		}
	}

	return fmt.Errorf("quality check '%s' not found", checkName)
}

// AddLearning records a learning discovery
func (o *OrchestratorWithAgentDoc) AddLearning(agent, pattern, description, impact string) error {
	doc := o.docManager.GetDoc()
	doc.AddLearning(agent, pattern, description, impact)
	return o.docManager.Save()
}

// AddGotcha records a gotcha/pitfall
func (o *OrchestratorWithAgentDoc) AddGotcha(gotcha string) error {
	doc := o.docManager.GetDoc()
	doc.AddGotcha(gotcha)
	return o.docManager.Save()
}
