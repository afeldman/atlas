/**
 * Second Brain Command
 * Query Obsidian vault + augment with LLM knowledge
 */

import { llmManager } from "../llms/manager.ts";
import { ObsidianVault } from "../obsidian/vault.ts";
import type { AtlasConfig } from "../config/index.ts";
import { showResponse, showError, showLoading, showInfo } from "../ui/index.ts";
import type { LLMConfig } from "../llms/types.ts";
import { cyan, bold, gray } from "https://deno.land/std@0.208.0/fmt/colors.ts";

export interface SecondBrainOptions {
  provider?: string;
  model?: string;
  createNew?: boolean;
  maxResults?: number;
}

export async function secondBrainCommand(
  query: string,
  config: AtlasConfig,
  options: SecondBrainOptions = {}
): Promise<void> {
  if (!config.obsidianVaultPath) {
    showError("Obsidian vault path not configured");
    console.log(
      "Set obsidianVaultPath in ~/.config/atlas/config.yaml or OBSIDIAN_VAULT env var"
    );
    Deno.exit(1);
  }

  const provider = options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const maxResults = options.maxResults || 3;

  try {
    showInfo(`🧠 Querying second brain: "${query}"`);
    console.log();

    // Step 1: Search vault
    console.log(`${cyan("Step 1/3")} - Searching vault...`);
    const stop1 = showLoading("Searching Obsidian vault...");

    const vault = new ObsidianVault(config.obsidianVaultPath);
    const vaultResults = await vault.queryVault(query);
    const relevantNotes = vaultResults.slice(0, maxResults);

    stop1?.();
    console.log(`Found ${relevantNotes.length} relevant note(s)`);
    console.log();

    // Step 2: Augment with LLM
    console.log(`${cyan("Step 2/3")} - Augmenting with LLM knowledge...`);
    const stop2 = showLoading("Asking LLM...");

    const llmConfig: Partial<LLMConfig> = {
      provider: provider as any,
      model,
    };

    if (provider === "lmstudio") {
      llmConfig.apiUrl = config.lmstudio.url;
    } else if (provider === "ollama") {
      llmConfig.apiUrl = config.ollama.url;
    }

    const context = relevantNotes.length > 0
      ? `Based on these notes from your vault:\n\n${relevantNotes
        .map((note, i) => `Note ${i + 1}:\n${note.slice(0, 500)}...`)
        .join("\n\n---\n\n")}\n\n`
      : "No relevant notes found in vault. ";

    const prompt = `${context}
Please provide a comprehensive answer to: "${query}"

Format your response with:
1. Direct answer
2. Key insights from the notes (if any)
3. Recommendations or next steps`;

    const response = await llmManager.chat(
      [{ role: "user", content: prompt }],
      llmConfig
    );

    stop2?.();

    // Step 3: Display and save
    console.log();
    console.log(`${cyan("Step 3/3")} - Saving to vault...`);

    showResponse(response.content, response.model, response.duration);

    if (options.createNew) {
      const filePath = await vault.saveNote({
        title: query.slice(0, 50),
        content: `# ${query}

**Query Date:** ${new Date().toISOString()}

## Answer

${response.content}

## Related Notes
${
  relevantNotes.length > 0
    ? relevantNotes
      .map((note, i) => `- Reference ${i + 1}: ${note.slice(0, 100)}...`)
      .join("\n")
    : "No related notes in vault"
}
`,
        folder: "Atlas-SecondBrain",
        tags: ["atlas", "second-brain", "query"],
      });
      console.log();
      console.log(`Saved to: ${filePath}`);
    }
  } catch (error) {
    showError(
      `Second brain failed: ${error instanceof Error ? error.message : String(error)}`
    );
    Deno.exit(1);
  }
}
