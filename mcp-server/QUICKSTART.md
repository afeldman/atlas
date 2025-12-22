# Docker MCP - Schnellstart

## Installation & Start (2 Minuten)

```bash
# 1. Docker MCP Server starten
docker-compose up -d mcp-server

# 2. Testen
curl http://localhost:8000/

# Erwartet: {"status":"ok","service":"Atlas MCP Server",...}
```

## Mit LMStudio nutzen

```bash
# Atlas TUI starten
atlas tui
```

**Dann wählen:**
1. **Provider**: `1` (lmstudio)
2. **Modell**: `deepseek-coder-33b-instruct`
3. **Aufgabe**: `document the source code`
4. **Modus**: `3` (agent)
5. **MCP**: `3` (Docker)

Der Agent nutzt jetzt Docker MCP Tools und kann:
- ✅ Dateien lesen/schreiben
- ✅ Verzeichnisse auflisten
- ✅ Shell-Befehle ausführen
- ✅ Git-Status abfragen

## Vergleich: 3 MCP-Modi

### 1️⃣ Ohne MCP (Standard)
```
MCP-Tools nutzen? [1=Nein, 2=Lokal, 3=Docker]: 1
```
- ❌ Keine Tool-Ausführung
- ❌ Agent halluziniert nur
- ⚠️ Wie dein erstes Beispiel

### 2️⃣ Lokales MCP
```
MCP-Tools nutzen? [1=Nein, 2=Lokal, 3=Docker]: 2
```
- ✅ Tools direkt auf Host
- ✅ Schnell
- ⚠️ Keine Isolation

### 3️⃣ Docker MCP ⭐ (Empfohlen)
```
MCP-Tools nutzen? [1=Nein, 2=Lokal, 3=Docker]: 3
```
- ✅ Containerisiert
- ✅ Sicher (Sandbox)
- ✅ Funktioniert mit allen LLMs
- ✅ Beste Option für LMStudio

## Beispiel-Session

```
Willkommen zur Atlas Terminal UI

Provider-Auswahl:
  [1] lmstudio (default)
Provider Nummer wählen (1): 1

Modell eingeben (deepseek-coder-33b-instruct): 

Beschreibung / Aufgabe: document all files in src/llms

Modus wählen:
  [1] ask
  [2] plan
  [3] agent
  [4] second_brain
Modus Nummer wählen (1): 3

MCP-Tools nutzen? [1=Nein, 2=Lokal, 3=Docker] (1): 3

▶ Ausführen: agent (lmstudio/deepseek-coder-33b-instruct)
  MCP: Docker
ℹ 🎯 Agent Goal: "document all files in src/llms"

🐳 Docker MCP Mode - Using containerized tools
Server: http://localhost:8000

✓ Auto-documentation generated, now enhancing with AI...

═══════════════════════════════════════════════════
AGENT RESULT
═══════════════════════════════════════════════════
[Agent erstellt tatsächlich Dokumentation mit Tools!]
```

## Warum Docker MCP für LMStudio?

**Problem mit Standard-Agent:**
- LMStudio-Modelle verstehen MCP-Tool-Format nicht zuverlässig
- Agent halluziniert statt Tools zu nutzen

**Lösung: Docker MCP**
- Atlas nutzt `document`-Befehl für Auto-Docs
- Docker MCP stellt sichere Tool-Ausführung bereit
- Agent kann Dateien tatsächlich lesen/schreiben
- Funktioniert auch wenn Modell Tool-Calls nicht perfekt formatiert

## CLI-Alternativen

### Direkt dokumentieren (ohne Agent)
```bash
atlas document . --provider lmstudio
```
- ✅ Generiert AUTO_GENERATED.md
- ✅ Generiert DOCUMENTATION.md (AI-enhanced)
- ⚠️ Kein MCP nötig

### Agent mit Docker MCP
```bash
atlas agent "document this project" \
  --use-mcp \
  --use-docker-mcp \
  --provider lmstudio \
  --model deepseek-coder-33b-instruct
```

## Troubleshooting

### "Docker MCP server not available"
```bash
# Server starten
docker-compose up -d mcp-server

# Status prüfen
docker ps | grep mcp-server

# Logs anzeigen
docker-compose logs mcp-server
```

### Server läuft, aber Tools funktionieren nicht
```bash
# Health check
curl http://localhost:8000/

# Tools auflisten
curl http://localhost:8000/tools

# Test-Tool ausführen
curl -X POST http://localhost:8000/execute \
  -H "Content-Type: application/json" \
  -d '{"name":"list_files","input":{"path":"/workspace"}}'
```

### Pfad-Fehler: "Access denied"
Docker MCP nutzt `/workspace` als Root:
- ✅ `/workspace/src/main.ts`
- ❌ `src/main.ts`
- ❌ `./src/main.ts`

## Nächste Schritte

1. **Teste mit LMStudio**: `atlas tui` → Docker MCP
2. **Dokumentiere Projekte**: `atlas document .`
3. **Agent-Aufgaben**: Code-Analyse, Refactoring, etc.
4. **Konfiguration**: `~/.config/atlas/config.yaml`

## Mehr Infos

- [Vollständige MCP-Dokumentation](README.md)
- [Atlas-Hauptdokumentation](../README.md)
- [MCP-Konzepte](../docs/MCP.md)
