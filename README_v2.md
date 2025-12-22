# Atlas CLI - Multi-LLM Agent & Second Brain v2.0

A powerful CLI for code assistance, planning, and second-brain operations powered by multiple LLMs (LMStudio, Ollama, Gemini, DeepSeek).

## Features

✨ **Multiple LLM Support**
- 🖥️ **LMStudio** - Local inference with OpenAI API
- 🐫 **Ollama** - Local models (Mistral, Llama, etc.)
- 🔷 **Gemini** - Google's API (cloud)
- 🔍 **DeepSeek** - Fast & cheap inference

🧠 **Four Operating Modes**
1. **ask** - Single prompt to any LLM
2. **agent** - Multi-step reasoning with task decomposition
3. **second_brain** - Query Obsidian vault + ask LLM
4. **plan** - Break down tasks into hierarchical action items

📝 **Obsidian Integration**
- Automatically save responses to vault
- Query existing notes
- Generate backlinks and references
- Organized by project/topic

🎨 **Beautiful CLI UI**
- ASCII art welcome screen
- Colored output with icons
- Loading spinners
- Provider status display

## Installation

### From Source

```bash
deno install -n atlas --allow-net --allow-read --allow-write --allow-env \
  --reload ./atlas.ts
```

### Using deno task

```bash
deno task install
```

## Configuration

Create `~/.config/atlas/config.yaml`:

```yaml
defaultProvider: lmstudio
defaultModel: deepseek-coder-33b-instruct

lmstudio:
  url: http://127.0.0.1:1234

ollama:
  url: http://localhost:11434

obsidianVaultPath: /Users/you/Obsidian/Vault

dbDir: .atlas
temperature: 0.7
maxTokens: 2000
```

### Environment Variables

```bash
export ATLAS_CONFIG=~/.config/atlas
export LMSTUDIO_URL=http://127.0.0.1:1234
export OLLAMA_URL=http://localhost:11434
export OBSIDIAN_VAULT=/path/to/vault
```

## Usage

### Ask Mode

Single prompt to an LLM:

```bash
atlas ask "Explain async/await in JavaScript"
atlas ask "Write a function that reverses a string" --save
atlas ask "Debug this code" --provider ollama --model mistral
```

Options:
- `--provider` - LLM provider (lmstudio, ollama, gemini, deepseek)
- `--model` - Model name
- `--save` - Save response to Obsidian vault
- `--temperature` - Model temperature (0-1)
- `--max-tokens` - Max tokens in response

### Agent Mode (Coming Soon)

Multi-step reasoning with task decomposition:

```bash
atlas agent "Build a REST API for user management"
```

Features:
- Breaks down complex tasks
- Generates code with multiple LLMs
- Iterative refinement
- Saves plan to Obsidian

### Second Brain Mode (Coming Soon)

Query Obsidian vault and ask LLM:

```bash
atlas second_brain "How do I deploy to Kubernetes?"
```

Features:
- Searches vault for relevant notes
- Augments with LLM knowledge
- Creates new notes with citations
- Auto-generates backlinks

### Plan Mode (Coming Soon)

Decompose tasks into action items:

```bash
atlas plan "Create a web scraper for news articles"
```

Features:
- Hierarchical task decomposition
- Time estimates
- Checklist format
- Export to Obsidian

### Other Commands

```bash
# Show available providers
atlas providers

# Initialize in current directory
atlas init

# Show current config
atlas config

# Development/testing
deno task dev test
deno task dev ask "What is Deno?"
```

## Prerequisites

Choose at least one LLM backend:

### LMStudio (Recommended)
- Download: https://lmstudio.ai
- Default: `http://127.0.0.1:1234`
- Models: deepseek-coder-33b, mistral, llama2

### Ollama
- Install: https://ollama.ai
- Default: `http://localhost:11434`
- Models: `ollama pull mistral`

### Gemini (Cloud)
```bash
export GEMINI_API_KEY="your-key"
```

### DeepSeek (Cloud)
```bash
export DEEPSEEK_API_KEY="your-key"
```

## Development

### Project Structure

```
atlas/
├── atlas.ts              # Main CLI entry
├── src/
│   ├── commands/         # Command handlers
│   │   ├── ask.ts
│   │   ├── agent.ts      # (coming)
│   │   ├── second_brain.ts
│   │   └── plan.ts
│   ├── llms/             # LLM providers
│   │   ├── types.ts
│   │   ├── lmstudio.ts
│   │   ├── ollama.ts
│   │   ├── manager.ts
│   │   └── (gemini, deepseek coming)
│   ├── obsidian/         # Obsidian integration
│   ├── config/           # Config management
│   ├── ui/               # UI components
│   ├── utils/            # Utilities
│   └── dev.ts            # Development entry
├── deno.json             # Deno config
└── deno.lock             # Dependency lock
```

### Running Locally

```bash
# Check syntax
deno task check

# Run dev mode with test
deno task dev test

# Ask a question
deno task dev ask "What is Deno?"

# Run main CLI
deno task build ask "Your question"
```

### Building & Testing

```bash
# Type check
deno check atlas.ts

# Format code
deno fmt

# Lint
deno lint

# Run tests (coming)
deno task test
```

## Roadmap

- [x] LMStudio provider
- [x] Ollama provider
- [x] Ask command
- [ ] Agent mode with reasoning loop
- [ ] Second brain (Obsidian search + LLM)
- [ ] Plan mode (task decomposition)
- [ ] Gemini provider
- [ ] DeepSeek provider
- [ ] Web UI dashboard
- [ ] Plugin system
- [ ] Multi-language support

## License

MIT

## Author

Anton Feldmann

---

**Status**: v2.0.0-beta (Ask mode working, other modes coming)

Enjoy building with Atlas! 🚀
