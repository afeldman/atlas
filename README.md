# Atlas CLI - Multi-LLM Agent & Second Brain

![Atlas Logo](docu/logo1.png)

A powerful TypeScript/Deno CLI for code assistance, planning, and second-brain operations powered by multiple LLMs.

## Features

### 🎯 Multiple LLM Support
- **🖥️ LMStudio** - Local inference (OpenAI-compatible, free, offline)
- **🐫 Ollama** - Local models like Mistral & Llama (free, offline)
- **🔷 OpenAI** - GPT-4 & GPT-3.5 (cloud, requires API key)
- **🧠 Mammoth** - Claude models via Mammoth API (cloud, requires API key)

### 🚀 Operating Modes
1. **ask** – Single-turn prompts to any LLM
2. **agent** – Multi-step reasoning with task decomposition + MCP tools
3. **plan** – Break down projects into hierarchical action items
4. **second_brain** – Query Obsidian vault + ask LLM
5. **document** – Auto-generate and AI-enhance project documentation

### 🔧 MCP (Model Context Protocol) Support
- **Local MCP** - Direct tool execution on host
- **Docker MCP** - Containerized tools in sandbox
- **5 Tools** - read_file, write_file, list_files, run_command, read_git
- **Works with all LLMs** - Even local models like LMStudio

### 📝 Obsidian Integration
- Save responses to your vault automatically
- Query existing notes for context
- Generate backlinks and references
- Organized by project/topic

### 🎨 Beautiful CLI
- ASCII art welcome screen
- Colored output with icons
- Loading spinners
- Real-time provider status

## Installation

### Requirements
- Deno 1.40+ ([install](https://deno.com))

### Quick Install

```bash
deno install -n atlas --allow-net --allow-read --allow-write --allow-env \
  https://raw.githubusercontent.com/afeldman/atlas/master/atlas.ts
```

### From Source

```bash
git clone https://github.com/afeldman/atlas.git
cd atlas
deno install -n atlas --allow-net --allow-read --allow-write --allow-env \
  --reload ./atlas.ts
```

## Configuration

Create `~/.config/atlas/config.yaml`:

```yaml
# Default provider and model
defaultProvider: lmstudio
defaultModel: deepseek-coder-33b-instruct

# Local Providers (free, no API key needed)
lmstudio:
  url: http://127.0.0.1:1234

ollama:
  url: http://localhost:11434

# Cloud Providers (API keys required)
openai:
  url: https://api.openai.com/v1
  apiKey: ${OPENAI_API_KEY}

mammoth:
  url: https://api.mammouth.ai/v1
  apiKey: ${MAMMOTH_API_KEY}

# MCP (Model Context Protocol) - Docker server for tools
mcp:
  serverUrl: http://localhost:8000
  enabled: false  # true = always use Docker MCP

# Obsidian Integration
obsidianVaultPath: /Users/you/Obsidian/Vault

# LLM Parameters
temperature: 0.7
maxTokens: 2000
dbDir: .atlas
```

### Environment Variables

```bash
# Cloud provider API keys
export OPENAI_API_KEY="sk-..."
export MAMMOTH_API_KEY="your-key"

# Override config path
export ATLAS_CONFIG=~/.config/atlas
```

## Usage

### Ask Mode
Single-turn conversations with any LLM:

```bash
# Use default provider
atlas ask "How do I center a div with CSS?"

# Specify provider and model
atlas ask "Write a Fibonacci function" --provider openai --model gpt-4
atlas ask "Explain quantum computing" --provider mammoth --model claude-3.5-sonnet
atlas ask "Refactor this code" --provider ollama --model mistral
```

### Agent Mode
Multi-step reasoning for complex tasks with optional MCP tools:

```bash
# Standard agent (task decomposition only)
atlas agent "Build a REST API for user management"

# With local MCP tools
atlas agent "Document this project" --use-mcp

# With Docker MCP (recommended for LMStudio)
atlas agent "Refactor src/llms" --use-mcp --use-docker-mcp

# Cloud providers
atlas agent "Create a caching strategy" --provider openai
```

### Document Mode
Auto-generate project documentation:

```bash
# Auto-generate + AI enhancement
atlas document .

# Specific directory
atlas document ./src/llms

# Only auto-docs (no AI enhancement)
atlas document . --no-enhance

# With specific provider
atlas document . --provider mammoth
```

### Plan Mode
Break down projects into hierarchical action items:

```bash
atlas plan "Build a web app for task management"
atlas plan "Setup CI/CD pipeline" --provider openai
```

### Second Brain
Query your Obsidian vault and get LLM-powered insights:

```bash
atlas second_brain "What's our architecture for authentication?"
atlas second_brain "Summarize recent design decisions" --provider openai
```

### GUI
Launch a simple GUI with four exclusive buttons:

```bash
atlas gui              # starts on http://localhost:7777
atlas gui 8888        # custom port
```

Nur ein Modus ist gleichzeitig aktiv (ask, plan, agent, second_brain). Die aktuelle Auswahl bleibt während der Laufzeit serverseitig erhalten.

### Terminal UI (TUI)
Start the ASCII-art Terminal UI with MCP support:

```bash
atlas tui
```

Interactive workflow:
1. Choose provider (lmstudio, ollama, openai, mammoth)
2. Enter model name
3. Enter task/description
4. Choose mode (ask, plan, agent, second_brain)
5. **For agent**: Choose MCP mode
   - `1` = No MCP (standard agent)
   - `2` = Local MCP (direct tool execution)
   - `3` = Docker MCP (containerized tools) ⭐ **Recommended for LMStudio**

Results are displayed directly in the terminal.

## Docker MCP (Recommended for Local Models)

Start the containerized MCP server:

```bash
# Start Docker MCP server
docker-compose up -d mcp-server

# Verify it's running
curl http://localhost:8000/

# Use with Atlas TUI
atlas tui  # then choose agent → Docker MCP (3)
```

**Warum Docker MCP?**
- ✅ Works reliably with LMStudio/Ollama
- ✅ Secure tool execution in sandbox
- ✅ Better than standard agent (no hallucination)
- ✅ Actually reads/writes files

See [mcp-server/QUICKSTART.md](mcp-server/QUICKSTART.md) for detailed guide.

## Docs
- Overview: docs/Overview.md
- Architecture: docs/Architecture.md
- Usage Guide: docs/Usage.md
- Configuration: docs/Configuration.md
- Providers: docs/Providers.md
- **MCP Integration**: docs/MCP.md
- **Docker MCP Quick Start**: mcp-server/QUICKSTART.md
- **Docker MCP Full Docs**: mcp-server/README.md
- Contributing: docs/Contributing.md
- Changelog: CHANGELOG.md
- Quickstart: QUICKSTART.md

## Lokale Einrichtung

### LMStudio
1. Download from [lmstudio.ai](https://lmstudio.ai)
2. Load a model (e.g., deepseek-coder-33b-instruct)
3. Start local server on port 1234
4. Set in config: `defaultProvider: lmstudio`

### Ollama
1. Download from [ollama.ai](https://ollama.ai)
2. Pull a model: `ollama pull mistral`
3. Models run on http://localhost:11434
4. Set in config: `defaultProvider: ollama`

## Cloud-Einrichtung

### OpenAI
1. Get API key from [platform.openai.com](https://platform.openai.com)
2. Set environment variable: `export OPENAI_API_KEY="sk-..."`
3. Run: `atlas ask "Your prompt" --provider openai --model gpt-4`

### Mammoth (Claude)
1. Get API key from [mammouth.ai](https://mammouth.ai)
2. Set environment variable: `export MAMMOTH_API_KEY="your-key"`
3. Run: `atlas ask "Your prompt" --provider mammoth --model claude-3.5-sonnet`

## Development

### Build & Run
```bash
deno check atlas.ts  # Type check
deno run --allow-net --allow-read --allow-write --allow-env atlas.ts ask "Test"  # Run locally
```

### Project Structure
```
atlas/
├── atlas.ts                    # Entry point
├── src/
│   ├── llms/                   # Provider implementations
│   │   ├── types.ts           # Interfaces
│   │   ├── lmstudio.ts        # LMStudio provider
│   │   ├── ollama.ts          # Ollama provider
│   │   ├── openai.ts          # OpenAI + Mammoth providers
│   │   └── manager.ts         # Provider routing
│   ├── commands/               # Operating modes
│   │   ├── ask.ts            # Single-turn prompts
│   │   ├── agent.ts          # Multi-step reasoning
│   │   ├── plan.ts           # Project planning
│   │   └── second_brain.ts   # Obsidian integration
│   ├── config/                # Configuration
│   ├── ui/                    # CLI output formatting
│   └── obsidian/              # Vault integration
├── deno.json                  # Project manifest
└── config.example.yaml        # Config template
```

## Troubleshooting

### "Provider not found"
- Ensure LMStudio/Ollama is running on the correct port
- Check your config.yaml has correct URLs

### "API key missing"
- Set environment variables: `export OPENAI_API_KEY="..."`
- Or add to ~/.config/atlas/config.yaml

### "Cannot find module"
- Run: `deno cache --reload atlas.ts`
- Restart your terminal

## License

Apache License 2.0 - See [LICENSE](LICENSE) file

## Contributing

Contributions welcome! Feel free to:
- Report bugs
- Suggest features
- Submit pull requests
- Improve documentation

---

Made with ❤️ for developers who love LLMs

## Next Steps

- **Sessions:** Mehrere parallele Chats mit benannten Sitzungen verwalten (z. B. pro Thema/Projekt). Empfohlenes Design:
  - CLI-Flag `--session <name>` für `ask`, `plan`, `agent`, `second_brain`.
  - Persistenz in `.atlas/sessions/<name>.json` inkl. Nachrichtenverlauf und Metadaten.
  - TUI/GUI-Auswahl einer aktiven Session; neues/wechseln/löschen.
  - Optional: Auto-Restore der letzten Session beim Start.
- **MCP-Verbesserungen:** Robustere Tool-Call-Parsing-Heuristiken, Streaming-Ausgaben und bessere Fehlerdiagnose; saubere Abstimmung mit LMStudio (HTTP-Payloads), um 400-Fehler zu vermeiden.
- **Dokumentation:** Erweiterte Architekturübersicht und Beispiele für jede Betriebsart; How-to für Docker MCP mit echten Workflows.
- **Qualität:** Linting/Tests ausbauen, CI-Checks hinzufügen und Beispieltests für Provider-Flows.
- **Konfiguration:** Session- und Verlaufsoptionen in `config.yaml` (z. B. maximale Verlaufslänge, Autosave, Default-Session).

Hinweis: Die Session-Funktion ist als nächste Implementierung vorgesehen. Bis zur Umsetzung kann der Verlauf manuell in Obsidian oder projektbezogenen Notizen organisiert werden.
