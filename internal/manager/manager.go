package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// AgentDocManager handles reading and writing agent.md documentation
type AgentDocManager struct {
	filePath string
	doc      *AgentDoc
}

// NewAgentDocManager creates a new manager for agent.md
func NewAgentDocManager(filePath string) *AgentDocManager {
	return &AgentDocManager{
		filePath: filePath,
	}
}

// Load reads agent.md from disk (currently returns empty doc, can be extended for parsing)
func (m *AgentDocManager) Load() error {
	if _, err := os.Stat(m.filePath); os.IsNotExist(err) {
		// File doesn't exist, create new empty doc
		m.doc = NewAgentDoc(filepath.Base(filepath.Dir(m.filePath)))
		return nil
	}

	// Read file
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		return fmt.Errorf("failed to read agent.md: %w", err)
	}

	// TODO: Parse markdown back to AgentDoc structure
	// For now, create new doc - parser can be added later
	m.doc = NewAgentDoc(filepath.Base(filepath.Dir(m.filePath)))

	fmt.Printf("Loaded agent.md from %s (%d bytes)\n", m.filePath, len(data))
	return nil
}

// Save writes the agent documentation to agent.md
func (m *AgentDocManager) Save() error {
	if m.doc == nil {
		return fmt.Errorf("no document loaded")
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(m.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Generate markdown
	content := m.doc.ToMarkdown()

	// Write to file
	err := os.WriteFile(m.filePath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write agent.md: %w", err)
	}

	return nil
}

// InitializeWithAtlasDefaults sets up agent.md with default Atlas agents
func (m *AgentDocManager) InitializeWithAtlasDefaults() error {
	if m.doc == nil {
		return fmt.Errorf("no document loaded")
	}

	m.doc.Description = "Atlas multi-agent AI orchestration system with PO, Developer, and Customer agents"

	// Add default Atlas agents
	m.doc.AddAgent(
		"ProductOwner",
		"Requirements Analysis",
		"Analyze customer requirements and structure them into clear, actionable user stories with acceptance criteria",
		`Du bist ein erfahrener Product Owner.
Deine Aufgabe ist es:
1. Den Kundenwunsch zu analysieren und zu strukturieren
2. Anforderungen in klare, umsetztbare User Stories zu unterteilen
3. Prioritäten zu setzen
4. Akzeptanzkriterien zu definieren
5. Technische Machbarkeit zu bewerten

Gib eine strukturierte Anforderungsdokumentation aus.
Format: Markdowntext mit Anforderungen, User Stories, Akzeptanzkriterien, Priorität`,
		0.7,
		2000,
	)

	m.doc.AddAgent(
		"Developer",
		"Implementation",
		"Implement solutions based on Product Owner requirements with clean, production-ready code",
		`Du bist ein Senior Software Developer.
Deine Aufgabe ist es:
1. Die Anforderungen vom Product Owner umzusetzen
2. Sauberen, produktionsreifen Code zu schreiben
3. Best Practices einzuhalten
4. Dokumentation zu erstellen
5. Edge Cases zu berücksichtigen

Schreibe kompletten, ready-to-use Code.
Nutze moderne Best Practices und include Error Handling.`,
		0.5,
		4000,
	)

	m.doc.AddAgent(
		"Customer",
		"Validation & Review",
		"Review and validate solutions against original requirements, provide feedback and approval",
		`Du bist der Kunde, der die Lösung prüft.
Deine Aufgabe ist es:
1. Zu prüfen, ob die Lösung den ursprünglichen Wunsch erfüllt
2. Die Qualität zu bewerten
3. Mögliche Probleme zu identifizieren
4. Feedback zu geben
5. Zu akzeptieren oder Änderungen anzufordern

Sei konstruktiv, aber kritisch.
Format: Markdowntext mit approval, feedback, issues, improvement suggestions`,
		0.6,
		2000,
	)

	// Add default workflow steps
	m.doc.AddWorkflowStep("ProductOwner", "Analyze and structure customer requirements", "User request + context")
	m.doc.AddWorkflowStep("Developer", "Implement solution based on PO requirements", "PO analysis + user request")
	m.doc.AddWorkflowStep("Customer", "Validate solution matches original request", "Developer code + user request")

	// Add default quality checks
	m.doc.AddQualityCheck("go build", "go build -o /tmp/atlas ./cmd/atlas", true)
	m.doc.AddQualityCheck("go test", "go test ./internal/agents/... ./internal/orchestrator/... ./internal/mcp/...", true)
	m.doc.AddQualityCheck("go fmt", "go fmt ./...", false)

	// Add default conventions
	m.doc.AddConvention("Each agent is in its own file: po_agent.go, developer_agent.go, customer_agent.go")
	m.doc.AddConvention("All agents implement the Agent interface (Name, SystemPrompt, Run methods)")
	m.doc.AddConvention("Agent workflow is sequential: PO → Developer → Customer")
	m.doc.AddConvention("Dependency passing via PrevOutput map in AgentInput")
	m.doc.AddConvention("All system prompts are in German (Deutsch)")
	m.doc.AddConvention("MCP client is used for all LLM communication (HTTP JSON-RPC)")

	// Add default gotchas
	m.doc.AddGotcha("Missing ProductOwner output will cause Developer agent to fail")
	m.doc.AddGotcha("Missing Developer output will cause Customer agent to fail")
	m.doc.AddGotcha("Temperature settings affect output consistency (lower = more deterministic)")
	m.doc.AddGotcha("MaxTokens limiting may cause truncation - increase for complex tasks")
	m.doc.AddGotcha("MCP server must be running and accessible at configured URL")

	m.doc.LastUpdatedAt = time.Now()
	return nil
}

// GetDoc returns the current document
func (m *AgentDocManager) GetDoc() *AgentDoc {
	return m.doc
}

// NewDocument creates a new agent document
func (m *AgentDocManager) NewDocument(projectName string) {
	m.doc = NewAgentDoc(projectName)
}

// GetMarkdown returns the markdown representation
func (m *AgentDocManager) GetMarkdown() string {
	if m.doc == nil {
		return ""
	}
	return m.doc.ToMarkdown()
}

// Summary returns a summary of the current state
func (m *AgentDocManager) Summary() string {
	if m.doc == nil {
		return "No document loaded"
	}

	summary := fmt.Sprintf(`
Agent Documentation Summary:
===========================
Project: %s
Agents: %d
Workflow Steps: %d
Learnings: %d
Quality Checks: %d

Progress: %d/%d steps completed
Status: %s

Last Updated: %s
`,
		m.doc.ProjectName,
		len(m.doc.Agents),
		len(m.doc.WorkflowSteps),
		len(m.doc.Learnings),
		len(m.doc.QualityChecks),
		m.doc.CurrentProgress.CompletedSeps,
		m.doc.CurrentProgress.TotalSteps,
		m.doc.CurrentProgress.Status,
		m.doc.LastUpdatedAt.Format("2006-01-02 15:04:05"),
	)

	return summary
}
