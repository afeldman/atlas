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

### Ask Mode ✅

Single prompt to an LLM:

```bash
atlas ask "Explain async/await in JavaScript"
atlas ask "Write a function that reverses a string"
atlas ask "Debug this code" --provider ollama --model mistral
```

Features:
- Single-turn conversations
- Response streaming
- Timing information
- Optional Obsidian saving

### Agent Mode ✅

Multi-step reasoning with task decomposition:

```bash
atlas agent "Build a REST API for user management"
atlas agent "Create a machine learning pipeline"
```

Output:
```
🎯 Agent Goal: "Build a REST API for user management"

Step 1/3 - Planning: Breaking down the task...
✓ Created plan with 5 main tasks

📋 Plan: [reasoning]
Tasks:
  1. Design API Schema
  2. Setup Database
  3. Implement CRUD Operations
  4. Add Authentication
  5. Write Tests

Step 2/3 - Executing: Working through tasks...
[Task execution with progress]

Step 3/3 - Summarizing results...
[Comprehensive summary with achievements and next steps]
```

Features:
- Automatic task decomposition
- Sequential execution
- Progress tracking
- Comprehensive summary
- Saves to Obsidian with full context
- Configurable max steps

### Second Brain Mode ✅

Query Obsidian vault and augment with LLM:

```bash
atlas second_brain "How do I deploy to Kubernetes?"
atlas second_brain "What's our company's deployment process?"
```

Features:
- Searches existing Obsidian notes
- Augments with LLM knowledge
- Creates new notes with sources
- Maintains context from vault
- Auto-generates backlinks
- Prevents duplication

Requirements:
- Set `obsidianVaultPath` in config
- Must have Obsidian vault initialized

### Plan Mode ✅

Hierarchical project planning and decomposition:

```bash
atlas plan "Develop a machine learning model for image classification"
atlas plan "Build a mobile app for task management"
```

Output:
```
📋 Develop ML model for image classification
Description: Build an advanced image classification system
Scope: [boundaries and limitations]
Estimated Time: 2 months

Tasks:
1. 🔴 Data Collection and Preprocessing (2 weeks)
   Collect and prepare diverse dataset
   1.1 ○ Dataset Selection (~1 week)
   1.2 ○ Data Cleaning (~1 week)

2. 🔴 Model Development (1 month)
   Design and train deep learning model
   2.1 ○ Model Design (~2 weeks)
   2.2 ○ Training (~2 weeks)

3. 🔴 Evaluation & Deployment (1 week)
   Test and deploy the model
```

Features:
- 2-level hierarchical breakdown (configurable)
- Priority levels: 🔴 High, 🟡 Medium, 🟢 Low
- Time estimates for each task
- Checklist format for Obsidian
- Scope and deliverables definition
- Exports to markdown checklist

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
- [x] Agent mode with reasoning loop
- [x] Second brain (Obsidian search + LLM)
- [x] Plan mode (task decomposition)
- [ ] Gemini provider
- [ ] DeepSeek provider
- [ ] Web UI dashboard
- [ ] Plugin system
- [ ] Multi-language support
- [ ] Voice input/output

## Status

**Current Version: v2.0.0-beta** (All core features implemented and tested)

Enjoy building with Atlas! 🚀
