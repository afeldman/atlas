#!/usr/bin/env -S deno run --allow-net --allow-read --allow-write --allow-env

/**
 * Atlas CLI Development Entry Point
 * For testing and debugging
 */

import { loadConfig } from "./src/config/index.ts";
import { showWelcome, showMenu, showProviders, showError, showSuccess } from "./src/ui/index.ts";
import { askCommand } from "./src/commands/ask.ts";
import { llmManager } from "./src/llms/manager.ts";

async function main() {
  const config = await loadConfig();

  console.clear();
  showWelcome();

  // Check available providers
  console.log("Checking available providers...");
  const available = await llmManager.getAvailableProviders();

  if (available.length === 0) {
    showError("No LLM providers available!");
    console.log("\nPlease start:");
    console.log("  1. LMStudio at http://127.0.0.1:1234");
    console.log("  2. OR Ollama at http://localhost:11434");
    Deno.exit(1);
  }

  showSuccess(`Found ${available.length} provider(s)`);
  showProviders(available, config.defaultProvider);

  // Show menu
  showMenu();

  // Get command from args or show interactive help
  const command = Deno.args[0];
  const args = Deno.args.slice(1);

  if (command === "ask" && args.length > 0) {
    const prompt = args.join(" ");
    console.log(`\nAsking: "${prompt}"\n`);
    await askCommand(prompt, config, {
      provider: config.defaultProvider,
      model: config.defaultModel,
    });
  } else if (command === "test") {
    console.log("\n🧪 Running tests...\n");
    
    // Test LMStudio connection
    try {
      const response = await llmManager.chat(
        [{ role: "user", content: "Say hello in one word" }],
        { provider: "lmstudio", model: "deepseek-coder-33b-instruct" }
      );
      showSuccess(`LMStudio works: "${response.content.trim()}"`);
    } catch (error) {
      showError(`LMStudio test failed: ${error.message}`);
    }
  } else {
    console.log("Usage:");
    console.log("  deno task dev ask <prompt>   - Ask a question");
    console.log("  deno task dev test           - Test LLM connections");
    console.log("\nExamples:");
    console.log("  deno task dev ask 'What is Deno?'");
    console.log("  deno task dev ask 'Explain this code: const x = 42;'");
  }
}

main().catch((error) => {
  const message = error instanceof Error ? error.message : String(error);
  showError(`Fatal error: ${message}`);
  console.error(error);
  Deno.exit(1);
});
