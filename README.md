# Atlas CLI - Multi-LLM Agent & Second Brain

![Atlas Logo](docu/logo1.png)

A powerful TypeScript/Deno CLI for code assistance, planning, and second-brain operations powered by multiple LLMs.

## Features

### 🎯 Multiple LLM Support
- **🖥️ LMStudio** - Local inference (OpenAI-compatible, free, offline)
- **🐫 Ollama** - Local models like Mistral & Llama (free, offline)
- **🔷 OpenAI** - GPT-4 & GPT-3.5 (cloud, requires API key)
- **🧠 Mammoth** - Claude models via Mammoth API (cloud, requires API key)

### 🚀 Four Operating Modes
1. **ask** - Single-turn prompts to any LLM
2. **agent** - Multi-step reasoning with task decomposition
3. **second_brain** - Query Obsidian vault + ask LLM
4. **plan** - Break down projects into hierarchical action items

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
Multi-step reasoning for complex tasks:

```bash
atlas agent "Build a REST API for user management"
atlas agent "Create a machine learning pipeline" --provider openai
atlas agent "Design a caching strategy" --provider mammoth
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

Only one mode can be active at a time (ask, plan, agent, second_brain). The page persists current selection on the server while running.

### Terminal UI (TUI)
Start the ASCII-art Terminal UI:

```bash
atlas tui
```
Choose provider, model, description, and then one of the four modes. Results are displayed directly in the terminal.

## Provider Comparison

| Feature | LMStudio | Ollama | OpenAI | Mammoth |
|---------|----------|--------|--------|---------|
| **Cost** | Free | Free | $ | $ |
| **Speed** | Depends | Depends | Fast | Fast |
| **Offline** | ✓ | ✓ | ✗ | ✗ |
| **Setup** | Easy | Easy | API Key | API Key |
| **Best For** | Deep reasoning | Coding | GPT-4 power | Claude models |

## Local Setup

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

## Cloud Setup

### OpenAI
1. Get API key from [platform.openai.com](https://platform.openai.com)
2. Set environment variable: `export OPENAI_API_KEY="sk-..."`
3. Run: `atlas ask "Your prompt" --provider openai --model gpt-4`

### Mammoth (Claude)
1. Get API key from [mammouth.ai](https://mammouth.ai)
2. Set environment variable: `export MAMMOTH_API_KEY="your-key"`
3. Run: `atlas ask "Your prompt" --provider mammoth --model claude-3.5-sonnet`

## Development

### Build
```bash
deno check atlas.ts  # Type check
deno run --allow-all atlas.ts ask "Test"  # Run locally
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
