# Contributing to Atlas

Willkommen! Wir freuen uns über dein Interesse an Atlas. Dieses Dokument erklärt, wie du zum Projekt beitragen kannst.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Project Structure](#project-structure)
- [Coding Guidelines](#coding-guidelines)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)
- [Issue Guidelines](#issue-guidelines)
- [Documentation](#documentation)

## 📜 Code of Conduct

### Unsere Standards

Wir verpflichten uns zu einem offenen und einladenden Umfeld. Beispiele für akzeptables Verhalten:

- ✅ Respektvolle und inklusive Sprache verwenden
- ✅ Unterschiedliche Standpunkte und Erfahrungen respektieren
- ✅ Konstruktive Kritik annehmen
- ✅ Fokus auf das Beste für die Community
- ✅ Empathie gegenüber anderen Community-Mitgliedern zeigen

Inakzeptables Verhalten:

- ❌ Beleidigende oder abwertende Kommentare
- ❌ Persönliche oder politische Angriffe
- ❌ Öffentliches oder privates Harassment
- ❌ Veröffentlichung privater Informationen ohne Erlaubnis
- ❌ Unprofessionelles Verhalten

## 🚀 Getting Started

### Prerequisites

- **Go 1.23+** installiert ([Download](https://go.dev/dl/))
- **Git** für Version Control
- **Docker** (optional, für MCP Server Tests)
- Editor mit Go-Support (VS Code, GoLand, etc.)

### Fork & Clone

```bash
# Repository forken auf GitHub
# Dann klonen:
git clone https://github.com/YOUR_USERNAME/atlas.git
cd atlas/atlas

# Upstream Remote hinzufügen
git remote add upstream https://github.com/afeldman/atlas.git
```

## 🛠️ Development Setup

### Installation Dependencies

```bash
# Go Module Dependencies installieren
go mod download

# Tools installieren (optional)
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Build & Run

```bash
# Binary bauen
go build -o atlas ./cmd/atlas

# Run direkt
go run ./cmd/atlas run "test task"

# Mit Debug-Logging
SLOG_LEVEL=debug go run ./cmd/atlas doctor
```

### Testing

```bash
# Alle Tests ausführen
go test ./... -v

# Mit Coverage
go test ./... -cover -coverprofile=coverage.out

# Coverage anzeigen
go tool cover -html=coverage.out

# Nur bestimmte Module
go test ./internal/agents -v
```

### Code Quality Checks

```bash
# Formatting
go fmt ./...

# Imports organisieren
goimports -w .

# Linting
golangci-lint run

# Vet
go vet ./...
```

## 📁 Project Structure

```
atlas/
├── cmd/atlas/                    # CLI Entry Points
│   ├── main.go                   # Hauptprogramm + Commands
│   └── agent.go                  # Agent Management Commands
│
├── internal/                     # Private Code (nicht importierbar)
│   ├── agents/                   # Agent Implementierungen
│   │   ├── types.go              # Agent Interface Definition
│   │   ├── po_agent.go           # Product Owner Agent
│   │   ├── developer_agent.go    # Developer Agent
│   │   ├── customer_agent.go     # Customer/Reviewer Agent
│   │   └── agents_test.go        # Agent Tests
│   │
│   ├── orchestrator/             # Multi-Agent Workflow
│   │   ├── orchestrator.go       # Orchestrierungslogik
│   │   ├── types.go              # Request/Result Structs
│   │   └── orchestrator_test.go  # Tests
│   │
│   ├── mcp/                      # Model Context Protocol
│   │   ├── client.go             # MCP Client
│   │   ├── types.go              # Protocol Types
│   │   ├── chat.go               # Chat/Stream Methods
│   │   ├── health.go             # Health Checks
│   │   └── client_test.go        # MCP Tests
│   │
│   ├── manager/                  # Agent Documentation
│   │   ├── agent_doc.go          # AgentDoc Structures
│   │   ├── manager.go            # File I/O Manager
│   │   ├── orchestrator_integration.go  # Workflow Integration
│   │   └── manager_test.go       # Manager Tests
│   │
│   ├── config/                   # Konfiguration
│   │   ├── config.go             # Config Loading (Viper)
│   │   └── config_test.go        # Config Tests
│   │
│   ├── tools/                    # Tool System
│   │   ├── tools.go              # Tool Implementations
│   │   └── tools_test.go         # Tool Tests
│   │
│   └── integration_test.go       # End-to-End Tests
│
├── docs/                         # Dokumentation
│   ├── Architecture.md           # System Design
│   ├── Configuration.md          # Config Reference
│   ├── MCP.md                    # MCP Protocol Details
│   ├── AgentDocumentation.md     # Agent.md System
│   ├── Usage.md                  # Usage Examples
│   └── Contributing.md           # Dieser File
│
├── go.mod                        # Go Module Definition
├── go.sum                        # Dependency Checksums
├── config.example.yaml           # Beispiel-Konfiguration
├── README.md                     # Projekt-Overview
└── LICENSE                       # MIT License
```

## 💻 Coding Guidelines

### Go Best Practices

#### Naming Conventions

```go
// ✅ GOOD
type AgentConfig struct {
    Provider   string
    MaxRetries int
}

func NewPOAgent(client MCPClient, model string) *POAgent {
    return &POAgent{
        client: client,
        model:  model,
    }
}

// ❌ BAD
type agentconfig struct {  // Nicht exportiert für Typen die exportiert sein sollen
    prov string             // Unklare Abkürzungen
}

func new_POAgent() {}      // Kein Underscore in Go-Namen
```

#### Error Handling

```go
// ✅ GOOD
func Run(ctx context.Context) error {
    result, err := doSomething()
    if err != nil {
        return fmt.Errorf("failed to do something: %w", err)
    }
    return nil
}

// ❌ BAD
func Run(ctx context.Context) error {
    result, err := doSomething()
    if err != nil {
        log.Fatal(err)  // Kein log.Fatal in Libraries
    }
    return nil
}
```

#### Context Handling

```go
// ✅ GOOD
func (a *Agent) Run(ctx context.Context, input AgentInput) (AgentOutput, error) {
    select {
    case <-ctx.Done():
        return AgentOutput{}, ctx.Err()
    default:
        // Continue
    }
    // ...
}

// ❌ BAD
func (a *Agent) Run(input AgentInput) (AgentOutput, error) {
    // Kein Context - unmöglich zu canceln
}
```

#### Interface Design

```go
// ✅ GOOD - Small interfaces
type Agent interface {
    Name() string
    Run(ctx context.Context, input AgentInput) (AgentOutput, error)
}

// ❌ BAD - Too large
type Agent interface {
    Name() string
    Run(ctx context.Context, input AgentInput) (AgentOutput, error)
    Configure(cfg Config) error
    Start() error
    Stop() error
    Reset() error
    Status() string
    // ... zu viele Methoden
}
```

### Code Style

- **Formatting**: Immer `go fmt` verwenden
- **Imports**: Gruppiert (stdlib, external, internal)
- **Comments**: Godoc-kompatibel, beginnend mit Funktionsname
- **Line Length**: Maximal 120 Zeichen (Richtlinie)
- **Blank Lines**: Logische Gruppierung mit Leerzeilen

### Package Organization

```go
// Imports gruppiert und sortiert
import (
    // Standard Library
    "context"
    "fmt"
    
    // External Dependencies
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
    
    // Internal Packages
    "github.com/afeldman/atlas/internal/agents"
    "github.com/afeldman/atlas/internal/mcp"
)
```

### Documentation

```go
// ✅ GOOD - Godoc-kompatible Kommentare
// NewPOAgent creates a new Product Owner agent with the given MCP client and model.
// The agent is responsible for requirements engineering and user story creation.
func NewPOAgent(client MCPClient, model string) *POAgent {
    return &POAgent{
        client: client,
        model:  model,
    }
}

// ❌ BAD
// creates po agent
func NewPOAgent(client MCPClient, model string) *POAgent {
    // ...
}
```

## 🧪 Testing

### Test Coverage Requirements

- **Minimum**: 80% coverage für neue Features
- **Critical Paths**: 100% coverage (orchestrator, mcp client)
- **Unit Tests**: Alle exportierten Funktionen/Methoden
- **Integration Tests**: End-to-End Workflows

### Test Structure

```go
// Folge Table-Driven Test Pattern
func TestAgentRun(t *testing.T) {
    tests := []struct {
        name    string
        input   AgentInput
        want    AgentOutput
        wantErr bool
    }{
        {
            name: "valid input",
            input: AgentInput{
                UserPrompt: "test",
                Context:    "",
            },
            want: AgentOutput{
                Success: true,
                Content: "result",
            },
            wantErr: false,
        },
        {
            name: "empty prompt",
            input: AgentInput{
                UserPrompt: "",
            },
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            agent := NewTestAgent()
            got, err := agent.Run(context.Background(), tt.input)
            
            if (err != nil) != tt.wantErr {
                t.Errorf("Run() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            
            if !tt.wantErr && got.Success != tt.want.Success {
                t.Errorf("Run() got = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Mock-based Testing

```go
// Mock für externe Dependencies
type MockMCPClient struct {
    chatFunc func(ctx context.Context, req ChatRequest) (ChatResponse, error)
}

func (m *MockMCPClient) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
    if m.chatFunc != nil {
        return m.chatFunc(ctx, req)
    }
    return ChatResponse{}, nil
}

// In Tests verwenden
func TestWithMock(t *testing.T) {
    mock := &MockMCPClient{
        chatFunc: func(ctx context.Context, req ChatRequest) (ChatResponse, error) {
            return ChatResponse{Content: "mock response"}, nil
        },
    }
    
    agent := NewPOAgent(mock, "test-model")
    // Test agent with mock
}
```

### Running Tests

```bash
# Alle Tests
go test ./... -v

# Mit Coverage
go test ./... -cover

# Einzelnes Package
go test ./internal/agents -v

# Einzelner Test
go test ./internal/agents -run TestPOAgent -v

# Race Detector
go test ./... -race

# Integration Tests
go test ./internal -run TestFull -v
```

## 🔄 Pull Request Process

### 1. Branch erstellen

```bash
# Feature Branch
git checkout -b feature/your-feature-name

# Bugfix Branch
git checkout -b fix/bug-description

# Docs Branch
git checkout -b docs/documentation-update
```

### 2. Änderungen vorbereiten

```bash
# Code Quality Checks
go fmt ./...
go vet ./...
golangci-lint run

# Tests ausführen
go test ./... -v

# Commit
git add .
git commit -m "feat: Add new agent type"
```

### Commit Message Convention

Wir folgen [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types**:
- `feat`: Neues Feature
- `fix`: Bug Fix
- `docs`: Dokumentation
- `test`: Tests hinzufügen/ändern
- `refactor`: Code-Umstrukturierung ohne Verhaltensänderung
- `chore`: Build/Dependencies/etc.

**Beispiele**:
```bash
feat(agents): Add parallel agent execution support
fix(mcp): Handle timeout errors correctly
docs(readme): Update installation instructions
test(orchestrator): Add integration tests
refactor(tools): Extract filesystem operations to separate package
```

### 3. Push & PR erstellen

```bash
# Push zu deinem Fork
git push origin feature/your-feature-name

# Auf GitHub PR erstellen
# https://github.com/afeldman/atlas/compare
```

### 4. PR Requirements

- ✅ **Beschreibung**: Was, Warum, Wie
- ✅ **Tests**: Alle Tests passing
- ✅ **Coverage**: Keine Reduzierung
- ✅ **Linting**: Keine Warnungen
- ✅ **Docs**: Bei Bedarf aktualisiert
- ✅ **Changeling**: Bei User-facing Changes

### 5. Review Process

1. Automated Checks müssen passing sein
2. Mindestens 1 Maintainer Review erforderlich  
3. Diskussion und Anpassungen nach Feedback
4. Merge nach Approval

## 📝 Issue Guidelines

### Issue Template

```markdown
## Description
[Klare Beschreibung des Problems/Features]

## Current Behavior
[Was passiert aktuell]

## Expected Behavior
[Was sollte passieren]

## Steps to Reproduce (for bugs)
1. 
2. 
3. 

## Environment
- OS: [macOS/Linux/Windows]
- Go Version: [1.23.x]
- Atlas Version: [commit hash oder version]

## Additional Context
[Screenshots, Logs, etc.]
```

### Labels

- `bug`: Etwas funktioniert nicht
- `enhancement`: Neues Feature oder Verbesserung
- `documentation`: Dokumentation needs update
- `good first issue`: Gut für neue Contributors
- `help wanted`: Extra Aufmerksamkeit gewünscht
- `question`: Weitere Information benötigt

## 📚 Documentation

### When to Update Docs

- Neue Features → README.md + docs/ aktualisieren
- API Changes → Godoc Kommentare aktualisieren
- Config Changes → Configuration.md aktualisieren
- Architecture Changes → Architecture.md aktualisieren

### Documentation Files

- **[README.md](../README.md)**: Projekt-Overview, Quick Start
- **[Architecture.md](Architecture.md)**: System Design
- **[Configuration.md](Configuration.md)**: Config Reference
- **[MCP.md](MCP.md)**: MCP Protocol Details
- **[AgentDocumentation.md](AgentDocumentation.md)**: Agent.md System
- **[Usage.md](Usage.md)**: Detailed Usage Guide
- **Godoc**: Inline Code-Dokumentation

### Godoc Standards

```go
// Package agents provides multi-agent implementations for the Atlas system.
// 
// The package includes three main agent types:
//   - POAgent: Product Owner for requirements engineering
//   - DeveloperAgent: Code implementation
//   - CustomerAgent: Quality assurance and review
//
// Each agent implements the Agent interface and can be composed via the
// orchestrator for complex workflows.
package agents

// Agent represents an AI agent that can process input and produce output.
// Implementations must be safe for concurrent use.
type Agent interface {
    // Name returns the unique identifier for this agent.
    Name() string
    
    // Run executes the agent with the given input and returns the result.
    // The context can be used to cancel long-running operations.
    Run(ctx context.Context, input AgentInput) (AgentOutput, error)
}
```

## 🎯 Feature Development Workflow

### 1. Planning

- Issue erstellen mit detaillierter Beschreibung
- Diskussion mit Maintainern
- Design Review bei größeren Changes

### 2. Implementation

- Feature Branch erstellen
- TDD: Tests zuerst schreiben
- Code implementieren
- Documentation aktualisieren

### 3. Validation

```bash
# Build Check
go build ./...

# Tests (mit Race Detector)
go test ./... -race -cover

# Linting
golangci-lint run

# Integration Tests
go test ./internal -run TestFull -v
```

### 4. Submission

- PR erstellen mit ausführlicher Beschreibung
- CI Checks abwarten
- Review-Feedback addressieren
- Merge nach Approval

## 🚀 Release Process

(Für Maintainer)

1. Version Bump in `go.mod`
2. CHANGELOG.md aktualisieren
3. Tag erstellen: `git tag v1.x.x`
4. Push: `git push origin v1.x.x`
5. GitHub Release erstellen
6. Binary Builds veröffentlichen

## 💬 Communication

- **GitHub Issues**: Bug Reports, Feature Requests
- **GitHub Discussions**: Fragen, Ideen, Community
- **Pull Requests**: Code Reviews, Technical Discussion

## 🙏 Thank You!

Vielen Dank für dein Interesse an Atlas! Jeder Beitrag, egal wie klein, ist wertvoll.

---

**Questions?** Erstelle ein Issue oder starte eine Discussion auf GitHub.
