# Atlas Agent Documentation Management

## Übersicht

Das `agent.md` Manager-System für Atlas ist inspiriert von Ralphs `AGENTS.md` und dokumentiert:
- Alle konfigurierten Agenten mit System-Prompts
- Arbeitsschritte des Agent-Workflows
- Learnings aus vorherigen Iterationen
- Götchas (Fallstricke) und Best Practices
- Projekt-Konventionen
- Quality Checks und deren Status

Ähnlich wie Ralph iterative Learns zwischen Runs speichert, speichert Atlas Agent-Dokumentation persistent ab und macht sie über CLI sichtbar.

## Installation

Vorausgesetzt: Atlas ist bereits installiert

```bash
# Im Atlas-Projektverzeichnis:
./atlas agent init "MeinProjekt"
```

Dies erstellt `agent.md` mit:
- Allen 3 Standard-Agenten (ProductOwner, Developer, Customer)
- Standard-Workflow-Schritte
- Atlas-Default Conventions und Gotchas
- Quality Checks (go build, go test, go fmt)

## Verfügbare Kommandos

### `atlas agent init <project-name>`
Initialisiert `agent.md` mit Atlas-Standard-Konfiguration

```bash
atlas agent init "MyProject"
```

Output:
```
✅ Initialized agent.md for project: MyProject
📄 File: agent.md

Agent Documentation Summary:
===========================
Project: MyProject
Agents: 3
Workflow Steps: 3
Learnings: 0
Quality Checks: 3
...
```

### `atlas agent show`
Zeigt komplette Markdown-Dokumentation (wie CLAUDE.md in Ralph)

```bash
atlas agent show
```

Zeigt:
- Alle Agent-Definitionen mit Prompts
- Workflow-Schritte mit Status
- Bisherige Learnings
- Quality-Checks
- Gotchas und Conventions

### `atlas agent summary`
Zeigt Zusammenfassung des aktuellen Status

```bash
atlas agent summary

Agent Documentation Summary:
===========================
Project: Atlas
Agents: 3
Workflow Steps: 3
Learnings: 5
Quality Checks: 3

Progress: 2/3 steps completed
Status: in-progress

Last Updated: 2026-02-26 18:39:56
```

### `atlas agent list-agents`
Listet alle konfigurierten Agenten mit Rollen auf

```bash
atlas agent list-agents

📋 Configured Agents:
═══════════════════════════════════════════════════════════

1. ProductOwner
   Role: Requirements Analysis
   Temperature: 0.7 | Max Tokens: 2000
   Responsibility: Analyze customer requirements...

2. Developer
   Role: Implementation
   Temperature: 0.5 | Max Tokens: 4000
   Responsibility: Implement solutions based on PO requirements...

3. Customer
   Role: Validation & Review
   Temperature: 0.6 | Max Tokens: 2000
   Responsibility: Review and validate solutions...
```

### `atlas agent learnings`
Zeigt Patterns und Learnings aus vorherigen Iterationen

```bash
atlas agent learnings

📚 Learnings from Previous Iterations:
═══════════════════════════════════════════════════════════

• Prompt Engineering Pattern (ProductOwner) - 2026-02-26
  Description: German prompts work better for complex analysis
  Impact: Improved requirement structuring accuracy

• Token Optimization (Developer) - 2026-02-26
  Description: 4000 tokens often not fully utilized
  Impact: Consider 2500-3000 tokens for faster iteration
```

### `atlas agent gotchas`
Zeigt erfasste Fallstricke und Pitfalls

```bash
atlas agent gotchas

⚠️  Common Gotchas:
═══════════════════════════════════════════════════════════
• Missing ProductOwner output will cause Developer agent to fail
• Missing Developer output will cause Customer agent to fail
• Temperature settings affect output consistency
• MaxTokens limiting may cause truncation
• MCP server must be running and accessible
```

## Agent.md Datei-Struktur

```markdown
# Agent Workflow Documentation

**Project:** MyProject

**Description:** Atlas multi-agent AI orchestration...

## Agents

### ProductOwner
**Role:** Requirements Analysis
**Temperature:** 0.7 | **Max Tokens:** 2000
**System Prompt:** [German prompt...]

### Developer
**Role:** Implementation
**Temperature:** 0.5 | **Max Tokens:** 4000
**System Prompt:** [German prompt...]

### Customer
**Role:** Validation & Review
**Temperature:** 0.6 | **Max Tokens:** 2000
**System Prompt:** [German prompt...]

## Workflow Steps

### Step 1: Analyze and structure requirements
**Status:** not-started
**Input:** User request + context
**Output:** [Will be populated after run]

### Step 2: Implement solution
**Status:** not-started
**Input:** PO analysis + user request
**Output:** [Will be populated after run]

### Step 3: Validate solution
**Status:** not-started
**Input:** Developer code + user request
**Output:** [Will be populated after run]

## Learnings from Previous Iterations

### Pattern Name (Agent Name)
**Date:** 2026-02-26
**Description:** What was discovered
**Impact:** Why it matters

## Common Gotchas

• First gotcha...
• Second gotcha...

## Project Conventions

• Convention 1: Code organization...
• Convention 2: Naming patterns...

## Quality Checks

- **go build** (Required): Status: not-run
- **go test** (Required): Status: not-run
- **go fmt** (Optional): Status: not-run
```

## Integration mit Orchestrator

Der Manager kann mit dem Orchestrator integriert werden für automatische Dokumentation:

```go
// Orchestrator mit auto-dokumentation
orch, err := manager.NewOrchestratorWithAgentDoc(
    poAgent,
    devAgent,
    custAgent,
    "agent.md",
)

// Run dokumentiert automatisch
result, err := orch.Run(ctx, request)

// Learnings hinzufügen
orch.AddLearning(
    "Developer",
    "Token Optimization",
    "4000 tokens often not fully used",
    "May optimize for 2500-3000 tokens",
)

// Gotchas aufzeichnen
orch.AddGotcha("Always check MCP server is running")

// Quality Checks aufzeichnen
orch.RecordQualityCheckResult("go test", passed, output)
```

## Workflow mit agent.md (Wie Ralph + Atlas)

1. **Init:** `atlas agent init "MyProject"` erstellt agent.md mit Defaults

2. **Run:** `atlas run "Create REST API"`
   - Dokumentiert PO Analysis
   - Dokumentiert Developer Code
   - Dokumentiert Customer Review
   - Speichert Learnings

3. **Review:** `atlas agent show` zeigt komplette Dokumentation
   - Was wurde gelernt?
   - Welche Gotchas gab es?
   - Wie war der Status?

4. **Iterate:** Weitere Runs bauen auf Learnings auf
   - Nächste Agent-Iteration nutzt gespeicherte Patterns
   - Gotchas werden beachtet
   - Conventions werde eingehalten

## Best Practices

### 1. Immediatley nach jedem Run
```bash
atlas agent learnings  # Überprüfe was gelernt wurde
atlas agent summary    # Überprüfe Progress
```

### 2. Dokumentiere Patterns
Wenn du beobachtenst, dass etwas konsistent funktioniert:
```go
orch.AddLearning(
    "ProductOwner",
    "Structured Requirements Pattern",
    "German prompts + step-by-step breakdown works well",
    "Use this pattern in future requirements",
)
```

### 3. Capture Gotchas früh
Wenn etwas schief geht:
```go
orch.AddGotcha("Developer needs minimum 3500 tokens for HTTP endpoints")
```

### 4. Track Quality History
Mit jedem Build/Test:
```go
orch.RecordQualityCheckResult("go test", testsPassed, output)
```

## Ralph-Parallelen

| Ralph | Atlas |
|-------|-------|
| `AGENTS.md` | `agent.md` |
| `prompt.md` / `CLAUDE.md` | Agent System Prompts |
| `prd.json` | Agent Input/Output Workflow |
| `progress.txt` | Learnings + Gotchas |
| Skills (Amp/Claude) | Atlas 3-Agent Workflow |
| Autonomous loop | Can be integrated with auto-docs |

## CLI Usage Examples

```bash
# Vollständigen Workflow starten
atlas agent init "MyNewFeature"
atlas agent show                    # Review default configuration

# Nach Execution
atlas run "Create user authentication"

# Review results
atlas agent summary                 # Überprüfe Status
atlas agent learnings              # Überprüfe Learnings
atlas agent gotchas                # Überprüfe kritische Issues
atlas agent list-agents            # Überprüfe Agent-Konfiguration

# Nächste Iteration
atlas agent init "MyNextFeature"   # Neuer Run
# (Agent-Dokumentation wird mit neuen Learnings upgedatet)
```

## Dateien & Module

- **`internal/manager/agent_doc.go`** - Core Dokumentations-Struktur
- **`internal/manager/manager.go`** - File I/O und Markdown-Export
- **`internal/manager/orchestrator_integration.go`** - Orchestrator-Integration
- **`internal/manager/manager_test.go`** - Unit Tests
- **`cmd/atlas/agent.go`** - CLI-Kommandos
- **`agent.md`** - Generierte Dokumentations-Datei (in Projekt-Root)

## Technische Details

### Datenfluss

```
atlas run "..."
    ↓
Orchestrator.Run()
    ↓
OrchestratorWithAgentDoc.Run()
    ↓
AgentDocManager.Save() 
    ↓
agent.md (Markdown file)
    ↓
atlas agent show / summary / learnings
```

### Persistierung

Alle Daten werden in `agent.md` als strukturiertes Markdown gespeichert:
- Leicht editierbar (Text-Editor)
- Git-versionierbar
- Menschenlesbar
- Kein Binärformat

### Concurrency-Safe

Die Manager-Implementierung ist sicher für:
- Sequenzielle Agent-Läufe
- Einzeitige File-Writes
- Parallele Lesevorgänge

## Zukunftserweiterungen

```go
// Sollten später möglich sein:

// 1. Parse agent.md back to AgentDoc
doc, err := mgr.LoadAndParse()

// 2. Markdown → JSON conversion (wie Ralph)
jsonConfig := agent_doc.ToJSON()

// 3. Agent-Performance Analytics
analytics := mgr.AnalyzePerformance() // Tokens usage, speed, etc.

// 4. Auto-prompt-tuning based on learnings
optimizedPrompt := mgr.GetOptimizedPrompt("Developer")

// 5. Export to Ralph prd.json format
ralphConfig := mgr.ConvertToRalphFormat()
```

---

**Integration Status**: ✅ Complete
**All Tests**: ✅ Passing (5/5 manager tests + 21 total)
**Build Status**: ✅ Success
**CLI Commands**: ✅ 6 agent subcommands available
