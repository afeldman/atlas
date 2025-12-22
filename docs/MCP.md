# MCP (Model Context Protocol) Integration

Atlas now includes full MCP support, allowing the agent to execute real tools (read/write files, run commands) instead of just planning.

## How MCP Works in Atlas

1. **User** gives goal: "Document the Atlas project"
2. **LLM Agent** breaks task into steps and calls tools
3. **MCP Server** executes tools (read files, write docs, run git)
4. **Agent** uses results to refine next steps
5. **Process repeats** until goal is complete

## Using MCP Agent

### CLI
```bash
atlas agent "Document this project" --provider openai --use-mcp
```

### GUI
- Select provider (OpenAI or Mammoth recommended)
- Enter goal/description
- Click "agent" button

### TUI
- Run: `atlas tui`
- Choose provider
- Select "agent" mode
- Confirm goal

**Note:** MCP works best with cloud providers (OpenAI, Mammoth). Local providers may struggle with complex tool reasoning.

## Available Tools

### read_file
Read the contents of a file.
```json
{"tool": "read_file", "input": {"path": "src/main.ts"}}
```

### write_file
Create or update a file.
```json
{"tool": "write_file", "input": {"path": "docs/new.md", "content": "# New Doc"}}
```

### list_files
List directory contents.
```json
{"tool": "list_files", "input": {"path": "src"}}
```

### run_command
Execute shell commands.
```json
{"tool": "run_command", "input": {"command": "deno check atlas.ts"}}
```

### read_git
Execute git commands.
```json
{"tool": "read_git", "input": {"command": "status"}}
```

## Examples

### Document a Project
```bash
atlas agent "Create comprehensive documentation for this project" \
  --provider openai \
  --model gpt-4 \
  --use-mcp
```

### Refactor Code
```bash
atlas agent "Refactor src/commands/ask.ts to reduce duplication" \
  --provider mammoth \
  --model claude-3.5-sonnet \
  --use-mcp
```

### Add Tests
```bash
atlas agent "Generate and add test files for all commands" \
  --provider openai \
  --use-mcp
```

## Architecture

- `src/mcp/server.ts` - Tool implementation
- `src/mcp/client.ts` - Agent loop (ask LLM → extract tools → execute → repeat)
- `src/mcp/types.ts` - Interfaces
- `src/commands/agent.ts` - Integration with `--use-mcp` flag

## Limitations

- Local models (LMStudio, Ollama) often struggle with tool reasoning
- Cloud models (OpenAI GPT-4, Mammoth Claude) work best
- Max 15 iterations to prevent infinite loops
- Tool calls must be valid JSON in code blocks

## Tips

- Use **clearer goals** for better tool planning
- **Cloud providers** are much more reliable than local
- **GPT-4** is better than GPT-3.5 for complex tasks
- **Mammoth/Claude** is excellent for documentation and analysis
- Start with **simple goals** to test tool execution
