# Atlas - Multi-Agent AI Orchestration System

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Tests](https://img.shields.io/badge/tests-passing-brightgreen.svg)](atlas/internal)

**Atlas** ist ein Production-Grade Multi-Agent AI Orchestration System, vollständig in Go implementiert, mit Model Context Protocol (MCP) Integration für flexible LLM-Provider-Unterstützung.

## 🎯 Features

- **Multi-Agent Workflow**: Orchestrierung von Product Owner → Developer → Customer Agents
- **MCP Protocol**: Abstraktion für beliebige LLM-Provider (OpenAI, Anthropic, Ollama, etc.)
- **Agent Documentation**: Ralph-inspiriertes `agent.md` System für kontinuierliches Lernen
- **Tool System**: Filesystem, Terminal und Git Integration
- **CLI Interface**: Cobra-basierte Commands für alle Operationen
- **Production-Ready**: Umfassende Tests, Error Handling, Logging

## 🚀 Quick Start

### Installation

```bash
# Repository klonen
git clone https://github.com/afeldman/atlas.git
cd atlas/atlas

# Binary kompilieren
go build -o atlas ./cmd/atlas

# Installation (optional)
sudo mv atlas /usr/local/bin/
```

### Konfiguration

```bash
# Beispiel-Konfiguration kopieren
cp config.example.yaml ~/.atlas/config.yaml

# Konfiguration bearbeiten
vim ~/.atlas/config.yaml
```

Minimale Konfiguration:
```yaml
providers:
  openai:
    type: mcp
    baseURL: http://localhost:3000
    model: gpt-4

agents:
  po:
    provider: openai
    model: gpt-4
    maxRetries: 3
    timeout: 60
  developer:
    provider: openai
    model: gpt-4
  customer:
    provider: openai
    model: gpt-4

logging:
  level: info
  format: text
```

### Erste Schritte

```bash
# Agent-Dokumentation initialisieren
atlas agent init my-project

# Multi-Agent Workflow ausführen
atlas run "Erstelle eine REST API für Benutzerverwaltung"

# Agent-Dokumentation anzeigen
atlas agent show

# Verfügbare Models anzeigen
atlas models

# System-Diagnostik
atlas doctor
```

## 📖 Documentation

- **[Architecture](docs/Architecture.md)**: Systemdesign und Komponenten
- **[Configuration](docs/Configuration.md)**: Detaillierte Konfigurationsoptionen
- **[MCP Protocol](docs/MCP.md)**: Model Context Protocol Integration
- **[Agent Documentation](docs/AgentDocumentation.md)**: agent.md System und Ralph-Parallelen
- **[Usage Guide](docs/Usage.md)**: Umfassende Nutzungsbeispiele
- **[Contributing](docs/Contributing.md)**: Contribution Guidelines

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────┐
│                CLI (Cobra)                       │
│  atlas run "user task"                          │
└─────────────────────────────────────────────────┘
                     │
┌─────────────────────────────────────────────────┐
│         Orchestrator (Multi-Agent)              │
│  PO → Developer → Customer                      │
│     (sequential with dependency passing)        │
└─────────────────────────────────────────────────┘
                     │
┌─────────────────────────────────────────────────┐
│         Agent Documentation Manager             │
│  Tracks learnings, gotchas, workflow steps     │
└─────────────────────────────────────────────────┘
                     │
┌─────────────────────────────────────────────────┐
│       MCP Client (LLM Abstraction)              │
│  Chat, Stream, Health                           │
└─────────────────────────────────────────────────┘
                     │
        ┌────────────┼────────────┬────────────┐
        │            │            │            │
    ┌────────┐  ┌────────┐  ┌────────┐  ┌────────┐
    │OpenAI  │  │Anthropic│  │Ollama  │  │Custom  │
    │API     │  │API     │  │Local   │  │Models  │
    └────────┘  └────────┘  └────────┘  └────────┘
```

### Projekt-Struktur

```
atlas/
├── cmd/atlas/                    # CLI Entry Points
│   ├── main.go                   # Hauptprogramm
│   └── agent.go                  # Agent-Management Commands
├── internal/
│   ├── agents/                   # Agent Implementierungen
│   │   ├── types.go              # Agent Interface
│   │   ├── po_agent.go           # Product Owner Agent
│   │   ├── developer_agent.go    # Developer Agent
│   │   ├── customer_agent.go     # Customer/Reviewer Agent
│   │   └── agents_test.go        # Tests (8)
│   ├── orchestrator/             # Multi-Agent Orchestrierung
│   │   ├── orchestrator.go       # Workflow Koordination
│   │   ├── types.go              # Request/Result Typen
│   │   └── orchestrator_test.go  # Tests (8)
│   ├── mcp/                      # Model Context Protocol Client
│   │   ├── client.go             # MCP Client
│   │   ├── types.go              # Protocol Types
│   │   ├── chat.go               # Chat/Stream Methods
│   │   ├── health.go             # Health Checks
│   │   └── client_test.go        # Tests (6)
│   ├── manager/                  # Agent Documentation Manager
│   │   ├── agent_doc.go          # AgentDoc Structures
│   │   ├── manager.go            # File I/O
│   │   ├── orchestrator_integration.go  # Workflow Integration
│   │   └── manager_test.go       # Tests (5)
│   ├── config/                   # Konfigurationsmanagement
│   │   ├── config.go             # Config Loading (Viper)
│   │   └── config_test.go        # Tests (11)
│   ├── tools/                    # Tool System
│   │   ├── tools.go              # Filesystem/Terminal/Git
│   │   └── tools_test.go         # Tests (17)
│   └── integration_test.go       # Integration Tests (6)
├── docs/                         # Dokumentation
│   ├── Architecture.md
│   ├── Configuration.md
│   ├── MCP.md
│   ├── AgentDocumentation.md
│   ├── Usage.md
│   └── Contributing.md
├── go.mod                        # Go Module Definition
└── config.example.yaml           # Beispiel-Konfiguration
```

## 🧪 Testing

```bash
# Alle Tests ausführen
go test ./... -v

# Mit Coverage
go test ./... -cover

# Nur bestimmte Module
go test ./internal/agents -v
go test ./internal/orchestrator -v
go test ./internal/mcp -v
go test ./internal/manager -v

# Integrationstest
go test ./internal -v -run TestFull
```

**Test Coverage**:
- **agents**: 8 Tests ✅
- **orchestrator**: 8 Tests ✅
- **mcp**: 6 Tests ✅
- **manager**: 5 Tests ✅
- **config**: 11 Tests ✅
- **tools**: 17 Tests ✅
- **integration**: 6 Tests ✅
- **Gesamt**: 61 Tests

## 🔧 Development

```bash
# Lokale Entwicklung
go run ./cmd/atlas run "test task"

# Mit Debug-Logging
SLOG_LEVEL=debug go run ./cmd/atlas run "test"

# Binary bauen
go build -o atlas ./cmd/atlas

# Tests während Entwicklung
go test -v ./internal/... -count=1
```

### Entwicklungsrichtlinien

- **Go Conventions**: Folgt Go Best Practices
- **Error Handling**: Strukturiertes Logging überall
- **Testing**: Unit Tests für alle Module erforderlich
- **Documentation**: Godoc-kompatible Kommentare
- **Architecture**: Clean separation of concerns

Siehe [Contributing.md](docs/Contributing.md) für Details.

## 🎨 CLI Commands

### Haupt-Commands

```bash
# Multi-Agent Workflow starten
atlas run "Erstelle eine REST API für Benutzer"

# Schnelle LLM-Anfrage
atlas ask "Was ist Go?"

# Verfügbare Models
atlas models

# Konfiguration initialisieren
atlas config init

# System-Diagnostik
atlas doctor
```

### Agent Management

```bash
# Agent-Dokumentation initialisieren
atlas agent init <project-name>

# Vollständige Dokumentation anzeigen
atlas agent show

# Status-Übersicht
atlas agent summary

# Agents auflisten
atlas agent list-agents

# Learnings anzeigen
atlas agent learnings

# Common Gotchas
atlas agent gotchas
```

## 🤖 Agent System

Atlas nutzt ein 3-Agenten-System für komplexe Aufgaben:

### 1. Product Owner Agent
- **Rolle**: Requirements Engineering
- **Input**: User Request + Context
- **Output**: User Stories, Akzeptanzkriterien, technische Anforderungen
- **Prompt**: Deutsch, 0.7 Temperature, 2000 Max Tokens

### 2. Developer Agent  
- **Rolle**: Code-Implementierung
- **Input**: PO Output + User Request
- **Output**: Code, Architektur, Tests, Dokumentation
- **Prompt**: Deutsch, 0.5 Temperature, 4000 Max Tokens

### 3. Customer Agent
- **Rolle**: Quality Assurance & Review
- **Input**: Developer Code + PO Requirements
- **Output**: Review, Verbesserungsvorschläge, Qualitätscheck
- **Prompt**: Deutsch, 0.6 Temperature, 2000 Max Tokens

Die Agents werden sequentiell ausgeführt mit Dependency-Passing über `PrevOutput` Map.

## 📊 Agent Documentation System

Atlas bietet ein Ralph-inspiriertes `agent.md` System:

```yaml
# agent.md Structure
agents:
  - name: ProductOwner
    role: Requirements Engineering
    system_prompt: "..."
    
workflow_steps:
  - id: 1
    name: Requirements Analysis
    agent: ProductOwner
    status: completed
    
learnings:
  - iteration: 1
    agent: Developer
    pattern: "Error handling pattern XYZ works well"
    
gotchas:
  - area: MCP Integration
    issue: "Timeout on large requests"
    solution: "Increase timeout in config"
```

Siehe [AgentDocumentation.md](docs/AgentDocumentation.md) für Details.

## 🔌 MCP Integration

Atlas nutzt das Model Context Protocol für LLM-Provider-Abstraktion:

```go
// Beliebiger Provider über MCP
client := mcp.NewMCPClient("http://localhost:3000")
response, err := client.Chat(ctx, mcp.ChatRequest{
    Messages: []mcp.ChatMessage{{
        Role:    "user",
        Content: "Hello",
    }},
    Model: "gpt-4",
})
```

**Unterstützte Provider**:
- OpenAI (via MCP Server)
- Anthropic Claude (via MCP Server)
- Ollama (lokal via MCP Server)
- LM Studio (lokal via MCP Server)
- Custom Models (eigener MCP Server)

Siehe [MCP.md](docs/MCP.md) für Implementierungsdetails.

## 🛠️ Tools

Atlas bietet integrierte Tools für Agents:

- **Filesystem**: Lesen/Schreiben von Dateien (`NewFilesystemTool`)
- **Terminal**: Command Execution (`NewTerminalTool`)
- **Git**: Repository Operations (`NewGitTool`)

```go
// Tool System
mgr := tools.NewToolManager()
mgr.Register(tools.NewFilesystemTool(true, []string{"/tmp"}))
mgr.Register(tools.NewTerminalTool(true, []string{"echo", "ls"}))
mgr.Register(tools.NewGitTool(true, "/project"))

result, err := mgr.RunTool(ctx, "filesystem", "read:/path/to/file")
```

## 📝 Configuration

Konfiguration über YAML-Datei (Standard: `~/.atlas/config.yaml`):

```yaml
providers:
  openai:
    type: mcp
    baseURL: http://localhost:3000
    apiKey: ${OPENAI_API_KEY}  # Environment Variable
    model: gpt-4
    
agents:
  po:
    provider: openai
    model: gpt-4
    temperature: 0.7
    maxTokens: 2000
    maxRetries: 3
    timeout: 60
    
tools:
  filesystem:
    enabled: true
    allowedPaths:
      - /tmp
      - /workspace
  terminal:
    enabled: false
  git:
    enabled: true
    
logging:
  level: info  # debug, info, warn, error
  format: text # text, json
```

Siehe [Configuration.md](docs/Configuration.md) für alle Optionen.

## 🐳 Docker Support

MCP Server über Docker ausführen:

```yaml
# docker-compose.yml
version: '3.8'
services:
  mcp-server:
    build: ./mcp-server
    ports:
      - "3000:3000"
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
```

```bash
# MCP Server starten
cd mcp-server
docker-compose up -d

# Atlas mit MCP Server verwenden
atlas run "test task"
```

## 🔍 Troubleshooting

### Common Issues

**Problem**: `atlas: command not found`
- **Lösung**: Binary in PATH installieren oder vollständigen Pfad verwenden

**Problem**: MCP Server Connection Failed
- **Lösung**: `atlas doctor` ausführen, MCP Server-Status prüfen

**Problem**: Agent Output leer
- **Lösung**: Model-Konfiguration prüfen, Logging auf `debug` setzen

**Problem**: Timeout bei großen Requests
- **Lösung**: `timeout` in Agent-Config erhöhen

Siehe [Usage.md](docs/Usage.md#troubleshooting) für mehr Details.

## 🤝 Contributing

Wir freuen uns über Contributions! Siehe [Contributing.md](docs/Contributing.md) für:

- Code of Conduct
- Development Setup
- Testing Guidelines
- Pull Request Process
- Code Style Guide

## 📜 License

MIT License - siehe [LICENSE](LICENSE) für Details.

## 🙏 Acknowledgments

- **Ralph** ([snarktank/ralph](https://github.com/snarktank/ralph)): Inspiration für Agent Documentation System
- **Model Context Protocol**: LLM-Provider-Abstraktion
- **Go Community**: Großartige Libraries und Tools

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/afeldman/atlas/issues)
- **Discussions**: [GitHub Discussions](https://github.com/afeldman/atlas/discussions)
- **Documentation**: [docs/](docs/)

## 🗺️ Roadmap

- [ ] Mehr LLM-Provider (Google, Cohere, etc.)
- [ ] Web-GUI für Agent Management
- [ ] Plugin-System für Custom Tools
- [ ] Distributed Agent Execution
- [ ] Vector Database Integration
- [ ] CI/CD Integration

---

**Made with ❤️ and Go**
