# Configuration

Atlas reads configuration from `~/.config/atlas/config.yaml` and environment variables.

## Example
```yaml
defaultProvider: lmstudio
defaultModel: deepseek-coder-33b-instruct

lmstudio:
  url: http://127.0.0.1:1234

ollama:
  url: http://localhost:11434

openai:
  url: https://api.openai.com/v1
  apiKey: ${OPENAI_API_KEY}

mammoth:
  url: https://api.mammouth.ai/v1
  apiKey: ${MAMMOTH_API_KEY}

obsidianVaultPath: /Users/you/Obsidian/Vault

temperature: 0.7
maxTokens: 2000
dbDir: .atlas
```

## Environment Variables
```bash
export OPENAI_API_KEY="sk-..."
export MAMMOTH_API_KEY="your-key"
export LMSTUDIO_URL="http://127.0.0.1:1234"
export OLLAMA_URL="http://localhost:11434"
export OBSIDIAN_VAULT="/path/to/vault"
```

## Provider Notes
- LMStudio: OpenAI-compatible local API
- Ollama: local models runnable via REST
- OpenAI: GPT-4/GPT-3.5 with API key
- Mammoth: Claude via OpenAI-compatible API
