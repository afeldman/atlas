# mcli – Mammouth/Claude Dev CLI

Small Go CLI that uses Mammouth's OpenAI-compatible API with Claude as the default coding model.

## Features

- `mcli init` – initialize a project (creates a local JSON DB dir, default `.mcli`)
- `mcli chat` – chat with an AI pair programmer, with per-project history stored via simdb
- `mcli explain` – explain code, store explanations in history **and** create Obsidian notes

## Config

Default config path: `$HOME/.config/mcli/config.yaml`

Example:

```yaml
api_base: https://api.mammouth.ai/v1
api_key_env: MAMMOUTH_API_KEY
default_model: claude-3.5-sonnet
obsidian_vault_path: /Users/anton/Obsidian/Vault
db_dir: .mcli
```

Set your Mammouth API key:

```bash
export MAMMOUTH_API_KEY="your-api-key"
```

## Usage

Initialize in a project:

```bash
mcli init
```

Chat:

```bash
mcli chat "Refactor this Airbyte updater helper"
```

Explain code and save to Obsidian:

```bash
mcli explain --file main.go --line 42 "What does this function do?"
```
