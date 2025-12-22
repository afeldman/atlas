#!/usr/bin/env -S deno run --allow-net --allow-read --allow-write --allow-env

/**
 * Atlas CLI - Multi-LLM Agent & Second Brain
 * Main entry point
 */

import { loadConfig } from "./src/config/index.ts";
import {
  showWelcome,
  showMenu,
  showProviders,
  showError,
  showSuccess,
} from "./src/ui/index.ts";
import { askCommand } from "./src/commands/ask.ts";
import { llmManager } from "./src/llms/manager.ts";

async function main() {
  const config = await loadConfig();
  const args = Deno.args;
  const command = args[0];

  if (!command || command === "help" || command === "-h" || command === "--help") {
    showWelcome();
    showMenu();
    console.log("Usage:");
    console.log("  atlas ask <prompt>              Ask a question");
    console.log("  atlas providers                 Show available LLM providers");
    console.log("  atlas init                      Initialize in current directory");
    console.log("  atlas config                    Show configuration");
    console.log("\nExamples:");
    console.log('  atlas ask "Explain async/await in JavaScript"');
    console.log('  atlas ask "Write a fibonacci function" --save');
    console.log("  atlas ask --provider ollama --model mistral \"Your question\"");
    return;
  }

  if (command === "version" || command === "-v" || command === "--version") {
    console.log("Atlas CLI v2.0.0");
    return;
  }

  if (command === "ask") {
    const prompt = args.slice(1).join(" ");
    if (!prompt) {
      showError("No prompt provided");
      Deno.exit(1);
    }
    await askCommand(prompt, config);
    return;
  }

  if (command === "providers") {
    const available = await llmManager.getAvailableProviders();
    if (available.length === 0) {
      showError("No LLM providers available.");
      console.log("\nMake sure one of these is running:");
      console.log("  • LMStudio: http://127.0.0.1:1234");
      console.log("  • Ollama: http://localhost:11434");
      Deno.exit(1);
    }
    showProviders(available, config.defaultProvider);
    return;
  }

  if (command === "init") {
    try {
      await Deno.mkdir(".atlas", { recursive: true });
      await Deno.writeTextFile(
        ".atlas/config.json",
        JSON.stringify({ initialized: true }, null, 2)
      );
      showSuccess("Atlas initialized in .atlas/");
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      showError(`Init failed: ${message}`);
      Deno.exit(1);
    }
    return;
  }

  if (command === "config") {
    console.log(JSON.stringify(config, null, 2));
    return;
  }

  showError(`Unknown command: "${command}"`);
  console.log("\nRun 'atlas help' for usage");
  Deno.exit(1);
}

main().catch((error) => {
  const message = error instanceof Error ? error.message : String(error);
  showError(`Fatal error: ${message}`);
  Deno.exit(1);
});
