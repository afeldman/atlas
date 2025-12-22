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
import { agentCommand } from "./src/commands/agent.ts";
import { secondBrainCommand } from "./src/commands/second_brain.ts";
import { planCommand } from "./src/commands/plan.ts";
import { documentCommand } from "./src/commands/document.ts";
import { llmManager } from "./src/llms/manager.ts";
import { guiCommand } from "./src/gui/command.ts";
import { tuiCommand } from "./src/tui/command.ts";

async function main() {
  const config = await loadConfig();
  const args = Deno.args;
  const command = args[0];

  if (!command || command === "help" || command === "-h" || command === "--help") {
    showWelcome();
    showMenu();
    console.log("Usage:");
    console.log("  atlas ask <prompt>              Ask a question");
    console.log("  atlas agent <goal>              Multi-step agent reasoning");
    console.log("  atlas document [dir]            Auto-generate project docs");
    console.log("  atlas second_brain <query>      Query Obsidian + LLM");
    console.log("  atlas plan <description>        Create project plan");
    console.log("  atlas providers                 Show available LLM providers");
    console.log("  atlas init                      Initialize in current directory");
    console.log("  atlas config                    Show configuration");
    console.log("  atlas gui                       Launch simple GUI (local server)");
    console.log("  atlas tui                       Terminal UI (ASCII art)");
    console.log("\nProviders:");
    console.log("  lmstudio                        Local DeepSeek (free, offline)");
    console.log("  ollama                          Local Mistral/Llama (free, offline)");
    console.log("  openai                          GPT-4/3.5 (cloud, $)");
    console.log("  mammoth                         Claude via Mammoth ($)");
    console.log("\nExamples:");
    console.log('  atlas ask "Explain async/await in JavaScript"');
    console.log('  atlas ask "Your question" --provider openai --model gpt-4');
    console.log('  atlas document . --provider mammoth  # Generate & enhance docs');
    console.log('  atlas document ./src/llms --no-enhance  # Auto-docs only');
    console.log('  atlas agent "Build a REST API for user management"');
    console.log('  atlas second_brain "How do I deploy to Kubernetes?"');
    console.log('  atlas plan "Create a web scraper for news articles"');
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

  if (command === "agent") {
    const goal = args.slice(1).join(" ");
    if (!goal) {
      showError("No goal provided");
      Deno.exit(1);
    }

    // Parse options from goal string
    const useMCP = goal.includes("--use-mcp");
    const useDockerMCP = goal.includes("--use-docker-mcp");
    const providerMatch = goal.match(/--provider\s+(\S+)/);
    const modelMatch = goal.match(/--model\s+(\S+)/);

    // Remove options from goal
    let cleanGoal = goal
      .replace(/--use-mcp/, "")
      .replace(/--use-docker-mcp/, "")
      .replace(/--provider\s+\S+/, "")
      .replace(/--model\s+\S+/, "")
      .trim();

    const provider = providerMatch?.[1];
    const model = modelMatch?.[1];

    await agentCommand(cleanGoal, config, {
      useMCP,
      useDockerMCP,
      provider,
      model,
    });
    return;
  }

  if (command === "document") {
    const projectRoot = args[1] || Deno.cwd();
    
    // Parse flags
    const enhance = !args.includes("--no-enhance");
    const providerMatch = args.join(" ").match(/--provider\s+(\S+)/);
    const modelMatch = args.join(" ").match(/--model\s+(\S+)/);
    const outputDirMatch = args.join(" ").match(/--output\s+(\S+)/);

    const provider = providerMatch?.[1];
    const model = modelMatch?.[1];
    const outputDir = outputDirMatch?.[1];

    await documentCommand(projectRoot, config, {
      enhance,
      provider,
      model,
      outputDir,
    });
    return;
  }

  if (command === "second_brain") {
    const query = args.slice(1).join(" ");
    if (!query) {
      showError("No query provided");
      Deno.exit(1);
    }
    await secondBrainCommand(query, config, { createNew: true });
    return;
  }

  if (command === "plan") {
    const description = args.slice(1).join(" ");
    if (!description) {
      showError("No description provided");
      Deno.exit(1);
    }
    await planCommand(description, config, { saveToObsidian: true });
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

  if (command === "gui") {
    const portArg = args[1];
    const port = portArg ? Number(portArg) : 7777;
    if (Number.isNaN(port)) {
      showError("Invalid port");
      Deno.exit(1);
    }
    await guiCommand({ port });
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

  if (command === "tui") {
    await tuiCommand(config);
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
