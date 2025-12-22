# Contributing

Thank you for your interest in improving Atlas!

## Development Setup

```bash
# Clone and enter project
git clone https://github.com/afeldman/atlas.git
cd atlas

# Check TypeScript
deno check atlas.ts

# Run locally
deno run --allow-net --allow-read --allow-write --allow-env atlas.ts ask "Test prompt"
```

## Code Style

- **TypeScript**: Strict mode, use interfaces for types
- **Formatting**: 2-space indent, max 100 chars per line
- **Comments**: Add JSDoc to public functions
- **Errors**: Use descriptive Error messages with context

## Adding a Provider

1. Create `src/llms/my-provider.ts`:
```typescript
import type { LLMProvider, ChatMessage, ChatResponse } from "./types.ts";

export class MyProvider implements LLMProvider {
  async chat(messages: ChatMessage[]): Promise<ChatResponse> {
    // Implementation
  }
  async isAvailable(): Promise<boolean> {
    // Check if API is reachable
  }
  async generateText(prompt: string): Promise<string> {
    // Text generation
  }
}
```

2. Register in `src/llms/manager.ts`:
```typescript
import { MyProvider } from "./my-provider.ts";
this.registerProvider("my-provider", new MyProvider());
```

3. Update `README.md` and `docs/Configuration.md`
4. Test with `atlas ask "test" --provider my-provider`

## Adding a Command

1. Create `src/commands/my-command.ts` with `myCommand()` export
2. Add handler in `atlas.ts`
3. Update help text and README
4. Test: `atlas my-command "args"`

## Testing

```bash
# No automated tests yet; manual testing required
deno run --allow-all atlas.ts <command> <args>
```

## Commit Convention

- `feat: add X feature`
- `fix: resolve X issue`
- `docs: update X documentation`
- `refactor: reorganize X code`

## Submitting Changes

1. Fork the repository
2. Create feature branch: `git checkout -b feat/my-feature`
3. Commit: `git commit -m "feat: describe change"`
4. Push: `git push origin feat/my-feature`
5. Open a pull request with description

## Areas for Contribution

- [ ] Streaming response support
- [ ] Web UI persistence (localStorage)
- [ ] Additional providers (Gemini, DeepSeek, etc.)
- [ ] Plugin system
- [ ] Automated tests
- [ ] Docker support
- [ ] Better error recovery

## Questions?

Open an issue or discussion on GitHub. We're happy to help!
