# Docker MCP Server

Atlas MCP (Model Context Protocol) Server in Docker für sichere Tool-Ausführung.

## Features

- 🐳 **Containerisiert** - Läuft isoliert in Docker
- 🔒 **Sicher** - Workspace-basierte Zugriffsrechte
- 🚀 **Einfach** - Ein Befehl zum Starten
- 🔧 **5 Tools** - read_file, write_file, list_files, run_command, read_git

## Quick Start

```bash
# MCP Server starten
docker-compose up -d mcp-server

# Server testen
curl http://localhost:8000/

# Atlas mit Docker MCP nutzen
atlas tui
# → Agent wählen
# → "3" für Docker MCP
```

## Architektur

```
┌─────────────────┐         ┌──────────────────┐
│  Atlas (Deno)   │◄───────►│  MCP Server      │
│  - Client       │  HTTP   │  (Docker)        │
│  - LLM Provider │ :8000   │  - FastAPI       │
│  - TUI/GUI      │         │  - 5 Tools       │
└─────────────────┘         │  - Python 3.11   │
                            └──────────────────┘
```

## Verfügbare Tools

### 1. **read_file**
Liest Dateiinhalte aus dem Workspace.

```json
{
  "name": "read_file",
  "input": {
    "path": "/workspace/src/main.ts"
  }
}
```

### 2. **write_file**
Schreibt Inhalte in Dateien.

```json
{
  "name": "write_file",
  "input": {
    "path": "/workspace/docs/NEW.md",
    "content": "# Documentation\n\nContent here..."
  }
}
```

### 3. **list_files**
Listet Verzeichnisinhalte auf.

```json
{
  "name": "list_files",
  "input": {
    "path": "/workspace/src"
  }
}
```

### 4. **run_command**
Führt Shell-Befehle aus (mit Sicherheitsbeschränkungen).

```json
{
  "name": "run_command",
  "input": {
    "command": "ls -la",
    "cwd": "/workspace"
  }
}
```

### 5. **read_git**
Führt Git-Befehle aus (nur read-only).

```json
{
  "name": "read_git",
  "input": {
    "command": "git status"
  }
}
```

## Verwendung

### CLI

```bash
# Mit Docker MCP
atlas agent "Document this project" --use-mcp --use-docker-mcp

# Ohne Docker (lokale Tools)
atlas agent "Document this project" --use-mcp
```

### TUI

```bash
atlas tui
```

1. Provider wählen (z.B. lmstudio)
2. Modell eingeben (z.B. deepseek-coder-33b-instruct)
3. Aufgabe eingeben: "document the source code"
4. Modus **3** (agent) wählen
5. MCP-Option **3** (Docker) wählen

### Programmatisch

```typescript
import { DockerMCPClient } from "./src/mcp/docker-client.ts";

const mcp = new DockerMCPClient({
  serverUrl: "http://localhost:8000"
});

// Check availability
const available = await mcp.isAvailable();
if (!available) {
  console.log("MCP server not running");
}

// Execute tool
const result = await mcp.executeTool({
  name: "read_file",
  input: { path: "/workspace/README.md" }
});

console.log(result.content);
```

## Konfiguration

### docker-compose.yml

```yaml
services:
  mcp-server:
    build: ./mcp-server
    ports:
      - "8000:8000"
    volumes:
      - .:/workspace:rw  # Projekt als /workspace mounten
    environment:
      - WORKSPACE_ROOT=/workspace
```

### Atlas Config (~/.config/atlas/config.yaml)

```yaml
mcp:
  serverUrl: http://localhost:8000
  enabled: false  # true = immer Docker MCP nutzen
```

## Sicherheit

### Workspace-Isolation
- Alle Tools arbeiten nur innerhalb `/workspace`
- Path-Traversal-Angriffe werden blockiert
- Absolute Pfade außerhalb des Workspace werden abgelehnt

### Befehlsfilterung
- Gefährliche Shell-Befehle werden blockiert:
  - `rm -rf /`
  - `dd if=...`
  - `mkfs`
  - `> /dev/...`
- Timeout: 30 Sekunden pro Befehl

### Git-Einschränkungen
Nur Read-Only Git-Befehle erlaubt:
- `git status`
- `git log`
- `git diff`
- `git show`
- `git branch`
- `git remote`

## Entwicklung

### Server lokal ausführen

```bash
cd mcp-server
pip install -r requirements.txt
python server.py
```

### Server neu bauen

```bash
docker-compose build mcp-server
docker-compose up -d mcp-server
```

### Logs anzeigen

```bash
docker-compose logs -f mcp-server
```

### Server stoppen

```bash
docker-compose down
```

## API Endpunkte

| Endpunkt | Methode | Beschreibung |
|----------|---------|--------------|
| `/` | GET | Health check |
| `/tools` | GET | Liste verfügbarer Tools |
| `/execute` | POST | Tool ausführen |

## Troubleshooting

### Server nicht erreichbar

```bash
# Status prüfen
docker-compose ps

# Server neu starten
docker-compose restart mcp-server

# Logs prüfen
docker-compose logs mcp-server
```

### "Access denied" Fehler

Stelle sicher, dass Pfade mit `/workspace` beginnen:

```json
// ✅ Korrekt
{"path": "/workspace/src/main.ts"}

// ❌ Falsch
{"path": "src/main.ts"}
{"path": "./src/main.ts"}
```

### Timeout bei Befehlen

Befehle haben 30 Sekunden Timeout. Für lange Operationen:
- Befehle aufteilen
- Background-Jobs vermeiden
- Skripte im Workspace ablegen und ausführen

## Beispiele

### Projekt dokumentieren

```bash
atlas tui
# → lmstudio
# → deepseek-coder-33b-instruct
# → "document all TypeScript files in src/"
# → agent (3)
# → Docker MCP (3)
```

### Code-Analyse

```bash
atlas agent "analyze code quality in src/" --use-docker-mcp
```

### Refactoring

```bash
atlas agent "refactor src/llms/manager.ts to use async/await" --use-docker-mcp
```

## Performance

- **Kaltstarts**: ~2-3 Sekunden (Docker build)
- **Tool-Ausführung**: ~10-50ms pro Call
- **Netzwerk-Overhead**: Minimal (localhost)
- **Maximale Iteration**: 15 (konfigurierbar)

## Vergleich: Docker vs. Lokal

| Feature | Docker MCP | Lokal MCP |
|---------|------------|-----------|
| **Isolation** | ✅ Container | ❌ Host |
| **Sicherheit** | ✅ Sandbox | ⚠️ Direkt |
| **Setup** | 🐳 Docker erforderlich | ✅ Sofort verfügbar |
| **Performance** | ~10ms Overhead | ✅ Schnell |
| **Portabilität** | ✅ Überall gleich | ⚠️ OS-abhängig |

## Best Practices

1. **Workspace-Pfade**: Immer `/workspace` verwenden
2. **Fehlerbehandlung**: `isError` in Responses prüfen
3. **Health Checks**: Server-Verfügbarkeit vor Agent-Start checken
4. **Timeouts**: Lange Befehle vermeiden (max 30s)
5. **Git**: Nur Read-Only-Operationen

## Lizenz

Apache 2.0 - Siehe [LICENSE](../LICENSE)
