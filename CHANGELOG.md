# Changelog

All notable changes to Atlas will be documented in this file.

## [2.0.0] - 2025-12-22

### Added
- **Complete Deno/TypeScript rewrite** from Go
- **Four operating modes**:
  - `ask`: Single-turn prompts
  - `agent`: Multi-step reasoning and execution
  - `plan`: Hierarchical project planning
  - `second_brain`: Obsidian vault search + LLM augmentation
- **Multiple LLM providers**:
  - LMStudio (local, free)
  - Ollama (local, free)
  - OpenAI (cloud, GPT-4/GPT-3.5)
  - Mammoth (cloud, Claude access)
- **GUI**: Minimal browser interface with provider selection and exclusive mode buttons
- **TUI**: Terminal UI with ASCII-art banner and interactive prompts
- **Obsidian integration**: Save responses and query vault notes
- **Beautiful CLI**: Colored output, ASCII art, loading spinners
- **Configuration system**: YAML config + env var overrides
- **Comprehensive documentation**: Quickstart, README, architecture guides

### Fixed
- Global `deno install` now works with full URLs instead of import maps
- Provider detection respects API key availability
- Error handling for missing configuration

### Changed
- Migrated from Go CLI to Deno/TypeScript
- Simplified command parsing (no cliffy dependency)
- Improved error messages for missing providers

---

## [1.0.0] - Initial Release (Go)

### Added
- Basic CLI for Mammoth/Claude interactions
- Project initialization
- Chat and code explanation modes
- Obsidian vault integration

[Unreleased]: https://github.com/afeldman/atlas/compare/v2.0.0...HEAD
[2.0.0]: https://github.com/afeldman/atlas/releases/tag/v2.0.0
