# Architecture

Atlas is organized into modular components:

## Entry Point
- atlas.ts: command parsing, help, routing

## Commands
- src/commands/ask.ts: single prompt
- src/commands/agent.ts: multi-step execution
- src/commands/plan.ts: project plan generation
- src/commands/second_brain.ts: Obsidian search + augmentation

## LLM Providers
- src/llms/types.ts: common interfaces
- src/llms/manager.ts: provider registration + routing
- src/llms/lmstudio.ts: local LMStudio
- src/llms/ollama.ts: local Ollama
- src/llms/openai.ts: OpenAI + Mammoth providers

## UI Layers
- src/gui/*: Browser-based GUI with Deno HTTP server
- src/tui/command.ts: Terminal UI with ASCII-art and prompts
- src/ui/*: CLI formatting and status outputs

## Configuration & Storage
- src/config/index.ts: load and validate Atlas configuration
- Obsidian integration: src/obsidian/vault.ts

## Data Flow
1. CLI/GUI/TUI captures provider, model, description, mode
2. Request is routed to command with `LLMConfig`
3. `llmManager` calls selected provider
4. Response is displayed and optionally saved (Obsidian)
