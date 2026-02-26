package manager

import (
	"os"
	"testing"
)

func TestAgentDocCreation(t *testing.T) {
	doc := NewAgentDoc("TestProject")

	if doc.ProjectName != "TestProject" {
		t.Errorf("Expected ProjectName 'TestProject', got '%s'", doc.ProjectName)
	}

	if doc.Title != "Agent Workflow Documentation" {
		t.Errorf("Expected Title 'Agent Workflow Documentation', got '%s'", doc.Title)
	}
}

func TestAddAgent(t *testing.T) {
	doc := NewAgentDoc("TestProject")
	doc.AddAgent("TestAgent", "Test Role", "Test Responsibility", "Test Prompt", 0.7, 2000)

	if len(doc.Agents) != 1 {
		t.Errorf("Expected 1 agent, got %d", len(doc.Agents))
	}

	if doc.Agents[0].Name != "TestAgent" {
		t.Errorf("Expected agent name 'TestAgent', got '%s'", doc.Agents[0].Name)
	}
}

func TestInitializeWithAtlasDefaults(t *testing.T) {
	tmpFile := "/tmp/test-atlas-defaults.md"
	defer os.Remove(tmpFile)

	mgr := NewAgentDocManager(tmpFile)
	mgr.NewDocument("TestProject")

	err := mgr.InitializeWithAtlasDefaults()
	if err != nil {
		t.Errorf("Failed to initialize with defaults: %v", err)
	}

	doc := mgr.GetDoc()

	// Check agents
	if len(doc.Agents) != 3 {
		t.Errorf("Expected 3 agents, got %d", len(doc.Agents))
	}

	// Check workflow steps
	if len(doc.WorkflowSteps) != 3 {
		t.Errorf("Expected 3 workflow steps, got %d", len(doc.WorkflowSteps))
	}

	// Check quality checks
	if len(doc.QualityChecks) < 2 {
		t.Errorf("Expected at least 2 quality checks, got %d", len(doc.QualityChecks))
	}

	// Check conventions
	if len(doc.ProjectConventions) == 0 {
		t.Error("Expected project conventions to be set")
	}

	// Check gotchas
	if len(doc.CommonGotchas) == 0 {
		t.Error("Expected common gotchas to be set")
	}
}

func TestAgentDocManagerSave(t *testing.T) {
	tmpFile := "/tmp/test-agent-save.md"
	defer os.Remove(tmpFile)

	mgr := NewAgentDocManager(tmpFile)
	mgr.NewDocument("TestProject")
	mgr.GetDoc().AddAgent("TestAgent", "Test Role", "Test Responsibility", "Test Prompt", 0.7, 2000)

	err := mgr.Save()
	if err != nil {
		t.Errorf("Failed to save: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Error("Expected file to be created")
	}
}

func TestSummary(t *testing.T) {
	tmpFile := "/tmp/test-summary.md"
	defer os.Remove(tmpFile)

	mgr := NewAgentDocManager(tmpFile)
	mgr.NewDocument("TestProject")
	mgr.InitializeWithAtlasDefaults()

	summary := mgr.Summary()

	if summary == "" {
		t.Error("Expected non-empty summary")
	}

	if len(summary) < 50 {
		t.Error("Expected summary to contain meaningful content")
	}
}
