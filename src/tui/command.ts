import { loadConfig, type AtlasConfig } from "../config/index.ts";
import { llmManager } from "../llms/manager.ts";
import { askCommand } from "../commands/ask.ts";
import { planCommand } from "../commands/plan.ts";
import { agentCommand } from "../commands/agent.ts";
import { secondBrainCommand } from "../commands/second_brain.ts";
import { cyan, bold, gray, red } from "https://deno.land/std@0.208.0/fmt/colors.ts";

async function prompt(question: string, defaultValue = ""): Promise<string> {
  const q = defaultValue ? `${question} (${defaultValue}): ` : `${question}: `;
  await Deno.stdout.write(new TextEncoder().encode(q));
  const buf = new Uint8Array(1024);
  const n = await Deno.stdin.read(buf);
  const input = n ? new TextDecoder().decode(buf.subarray(0, n)).trim() : "";
  return input || defaultValue;
}

function asciiBanner(): string {
  const art = `
${cyan("      _        _           ")} ${bold(cyan("   _         _          "))}
${cyan("     / \\\  ___ | |_ __ _  ")} ${bold(cyan("  / \\\  _ __ | | ___  ___"))}
${cyan("    / _ \\\/ _ \\| __/ _` | ")} ${bold(cyan(" / _ \\| '_ \\\| |/ _ \\/ __|"))}
${cyan("   / ___/ (_) | || (_| |  ")} ${bold(cyan("/ ___ \\| |_) | |  __/\\\\__ \\"))}
${cyan("  /_/   \\___/ \\__\\__,_|  ")} ${bold(cyan("/_/   \\_\\ .__/|_|\\___||___/"))}
${cyan("                                ")} ${bold(cyan("       |_|                 "))}
`;
  return art;
}

export async function tuiCommand(cfg?: AtlasConfig) {
  const config = cfg || await loadConfig();
  console.clear();
  console.log(asciiBanner());
  console.log(gray("Willkommen zur Atlas Terminal UI"));
  console.log();

  // Providers
  const available = await llmManager.getAvailableProviders();
  if (available.length === 0) {
    console.log(red("Keine LLM-Provider verfügbar."));
    console.log("Starte LMStudio (127.0.0.1:1234) oder Ollama (localhost:11434)");
    return;
  }

  console.log(bold("Provider-Auswahl:"));
  available.forEach((p, i) => console.log(`  [${i + 1}] ${p}${p === config.defaultProvider ? " (default)" : ""}`));
  const provIndex = parseInt(await prompt("Provider Nummer wählen", "1"));
  const provider = available[Math.max(0, Math.min(available.length - 1, provIndex - 1))];

  // Model
  const model = await prompt("Modell eingeben", config.defaultModel || "");

  // Description
  console.log();
  const description = await prompt("Beschreibung / Aufgabe");

  // Mode
  console.log();
  console.log(bold("Modus wählen:"));
  const modes = ["ask", "plan", "agent", "second_brain"] as const;
  modes.forEach((m, i) => console.log(`  [${i + 1}] ${m}`));
  const modeIndex = parseInt(await prompt("Modus Nummer wählen", "1"));
  const mode = modes[Math.max(0, Math.min(modes.length - 1, modeIndex - 1))];

  // MCP options for agent mode
  let useMCP = false;
  let useDockerMCP = false;
  if (mode === "agent") {
    console.log();
    const mcpChoice = await prompt("MCP-Tools nutzen? [1=Nein, 2=Lokal, 3=Docker]", "1");
    if (mcpChoice === "2") {
      useMCP = true;
      useDockerMCP = false;
    } else if (mcpChoice === "3") {
      useMCP = true;
      useDockerMCP = true;
    }
  }

  console.log();
  console.log(cyan(`▶ Ausführen: ${mode} (${provider}/${model})`));
  if (useMCP) {
    console.log(gray(`  MCP: ${useDockerMCP ? "Docker" : "Lokal"}`));
  }

  try {
    if (mode === "ask") {
      await askCommand(description, config, { provider, model });
    } else if (mode === "plan") {
      await planCommand(description, config, { provider, model });
    } else if (mode === "agent") {
      await agentCommand(description, config, { 
        provider, 
        model,
        useMCP,
        useDockerMCP 
      });
    } else if (mode === "second_brain") {
      await secondBrainCommand(description, config, { provider, model, createNew: true });
    }
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e);
    console.log(red(`Fehler: ${msg}`));
  }

  console.log();
  const again = (await prompt("Nochmal ausführen? (y/N)", "N")).toLowerCase();
  if (again === "y" || again === "yes") {
    await tuiCommand(config);
  }
}
