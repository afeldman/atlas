# Atlas CLI - Quick Start Guide

## 5-Minute Setup

### 1. Prerequisites

**Option A: LMStudio (Recommended)**
- Download: https://lmstudio.ai
- Install and run LMStudio
- Load a model: e.g., `deepseek-coder-33b-instruct` (19GB)
- Runs on: `http://127.0.0.1:1234`

**Option B: Ollama**
- Install: https://ollama.ai
- Download model: `ollama pull mistral`
- Runs on: `http://localhost:11434`

### 2. Install Atlas

```bash
deno install -n atlas --allow-net --allow-read --allow-write --allow-env \
  https://raw.githubusercontent.com/afeldman/atlas/master/atlas.ts
```

Or from source:
```bash
git clone https://github.com/afeldman/atlas.git
cd atlas
deno task install
```

### 3. Configure (Optional)

Create `~/.config/atlas/config.yaml`:
```yaml
defaultProvider: lmstudio
defaultModel: deepseek-coder-33b-instruct
lmstudio:
  url: http://127.0.0.1:1234
```

Or set environment variables:
```bash
export DEEPSEEK_USE_LMSTUDIO=true
export LMSTUDIO_URL=http://127.0.0.1:1234
export DEEPSEEK_MODEL=deepseek-coder-33b-instruct
```

## 4 Ways to Use Atlas

### 1. Ask a Question
```bash
atlas ask "Explain closures in JavaScript"
```
**When to use:** Quick, single-answer questions

### 2. Multi-Step Agent
```bash
atlas agent "Build a REST API for user management"
```
**When to use:** Complex tasks that need planning and execution

### 3. Project Planning
```bash
atlas plan "Develop a machine learning model"
```
**When to use:** Create detailed project timelines and checklists

### 4. Second Brain (with Obsidian)
```bash
atlas second_brain "How do I deploy to Kubernetes?"
```
**When to use:** Combine vault knowledge with LLM for better answers

## Examples by Use Case

### Learning
```bash
atlas ask "Explain what a closure is in JavaScript"
atlas ask "How does async/await work?"
atlas ask "What is a monoid in Haskell?"
```

### Development
```bash
atlas ask "Fix this bug: [paste code]"
atlas agent "Add authentication to my Node app"
atlas plan "Refactor this legacy codebase"
```

### Project Management
```bash
atlas plan "Launch a new product feature"
atlas agent "Set up CI/CD pipeline"
atlas second_brain "What was our last deployment?"
```

### Research
```bash
atlas agent "Research alternatives to Redis for caching"
atlas second_brain "What have we documented about our architecture?"
atlas ask "Compare PostgreSQL vs MongoDB"
```

## Troubleshooting

### "No LLM providers available"
- Make sure LMStudio or Ollama is running
- Check URLs in config: `atlas config`
- Try: `atlas providers`

### Slow responses
- LMStudio is running on CPU: Use a smaller model
- Use ollama with `mistral` (7B) instead of `deepseek` (33B)
- Increase model's memory allocation

### Command not found
- Install with: `deno task install`
- Or run with full path: `deno run --allow-all atlas.ts ask "..."`

### Can't save to Obsidian
- Set `obsidianVaultPath` in config
- Path must point to existing Obsidian vault root

## Advanced Usage

### Custom Models
```bash
atlas ask "Your question" --model mistral
atlas agent "Your goal" --provider ollama --model neural-chat
```

### Change Temperature (creativity)
```bash
# More creative (0.9)
atlas ask "Generate 5 creative business ideas" --temperature 0.9

# More accurate (0.1)
atlas ask "Explain quantum mechanics" --temperature 0.1
```

### Max Response Length
```bash
# Longer response
atlas ask "Write a short novel" --max-tokens 4000
```

## Tips & Tricks

1. **Multi-LLM approach**: Use agent mode to get multiple perspectives
2. **Save everything**: Add `--save` to archive responses in Obsidian
3. **Iterate quickly**: Use ask mode for rapid feedback
4. **Build knowledge**: Use second_brain to accumulate learning
5. **Check providers**: Run `atlas providers` to see what's available

## Performance

| Provider | Speed | Quality | Cost | Offline |
|----------|-------|---------|------|---------|
| LMStudio | Fast | High | Free | ✓ |
| Ollama   | Fast | Medium | Free | ✓ |
| OpenAI   | Fast | Very High | $ | ✗ |
| Mammoth  | Fast | Very High | $ | ✗ |

## GUI & TUI

```bash
# Start Browser GUI
atlas gui

# Start Terminal UI
atlas tui
```

## Next Steps

- Read: `README.md` for full documentation
- Explore: Try all 4 commands with different goals
- Customize: Set up Obsidian integration
- Extend: Look at `src/` for contributing

## Getting Help

- `atlas help` - Show all commands
- `atlas --version` - Check version
- `atlas config` - View current configuration

---

**Happy coding with Atlas! 🧠**
