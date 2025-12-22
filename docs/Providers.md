# Getting Started with Providers

Each provider has different strengths. Here's how to set them up and when to use them.

## Local Providers (Free & Fast)

### LMStudio
**Best for:** Offline work, deep thinking, coding help

Setup:
1. Download from https://lmstudio.ai
2. Install and run
3. Load model: `deepseek-coder-33b-instruct` (19GB) or `mistral-7b` (4GB)
4. Server runs on http://127.0.0.1:1234

Use:
```bash
atlas ask "Explain this code" --provider lmstudio --model deepseek-coder-33b-instruct
```

### Ollama
**Best for:** Quick iterations, lightweight models

Setup:
1. Download from https://ollama.ai
2. Pull a model: `ollama pull mistral` or `ollama pull neural-chat`
3. Server runs on http://localhost:11434

Use:
```bash
atlas ask "What is Kubernetes?" --provider ollama --model mistral
```

## Cloud Providers (Fast & Quality)

### OpenAI (GPT-4 / GPT-3.5)
**Best for:** Production quality, complex reasoning

Setup:
1. Get API key from https://platform.openai.com
2. Set env var: `export OPENAI_API_KEY="sk-..."`
3. Or add to `~/.config/atlas/config.yaml`:
```yaml
openai:
  url: https://api.openai.com/v1
  apiKey: ${OPENAI_API_KEY}
```

Use:
```bash
atlas ask "Design a data pipeline" --provider openai --model gpt-4
```

### Mammoth (Claude 3.5 Sonnet, Claude 3 Opus)
**Best for:** Thoughtful analysis, long-form writing

Setup:
1. Get API key from https://mammouth.ai
2. Set env var: `export MAMMOTH_API_KEY="your-key"`
3. Or add to config:
```yaml
mammoth:
  url: https://api.mammouth.ai/v1
  apiKey: ${MAMMOTH_API_KEY}
```

Use:
```bash
atlas ask "Write a technical essay" --provider mammoth --model claude-3.5-sonnet
atlas agent "Plan our product launch" --provider mammoth
```

## Choosing a Provider

| Task | Provider | Reason |
|------|----------|--------|
| Quick questions | Ollama | Fast, free |
| Coding help | LMStudio | Specializes in code |
| Analysis & writing | Mammoth | Best reasoning |
| API exploration | OpenAI | Reliable, extensive |
| Offline work | LMStudio/Ollama | No internet required |
| Cost-sensitive | Local | Free |

## Environment Setup

```bash
# Local (free)
export LMSTUDIO_URL="http://127.0.0.1:1234"
export OLLAMA_URL="http://localhost:11434"

# Cloud (requires keys)
export OPENAI_API_KEY="sk-..."
export MAMMOTH_API_KEY="your-key"

# Obsidian (optional)
export OBSIDIAN_VAULT="/Users/you/Obsidian/Vault"
```

Or use `~/.config/atlas/config.yaml` (see docs/Configuration.md).

## Troubleshooting

### "No LLM providers available"
- Check if LMStudio or Ollama is running
- Verify URLs are correct: `atlas config`
- Try: `atlas providers`

### "API key missing" (Cloud providers)
- Set environment variable: `export OPENAI_API_KEY="sk-..."`
- Or add to config.yaml
- Check it's loaded: `atlas config` should show your API key or env var reference

### Slow responses
- Local models run on CPU by default; use smaller models (mistral-7b)
- Cloud providers are faster but cost money
- Temperature affects speed: lower = faster

### Model not found
- LMStudio: Load model in UI, make sure "Local Server" is running
- Ollama: `ollama pull mistral` to download first
- Cloud: Check model name spelling in command
