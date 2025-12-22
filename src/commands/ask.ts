/**
 * Ask Command
 * Send a single prompt to an LLM
 */

import { llmManager } from "../llms/manager.ts";
import type { AtlasConfig } from "../config/index.ts";
import { showResponse, showError, showLoading } from "../ui/index.ts";
import type { LLMConfig } from "../llms/types.ts";

export interface AskOptions {
  provider?: string;
  model?: string;
  saveToObsidian?: boolean;
  temperature?: number;
  maxTokens?: number;
}

export async function askCommand(
  prompt: string,
  config: AtlasConfig,
  options: AskOptions = {}
): Promise<void> {
  const provider = options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;

  try {
    const stopLoading = showLoading("Thinking...");

    const llmConfig: Partial<LLMConfig> = {
      provider: provider as any,
      model,
      temperature: options.temperature ?? config.temperature,
      maxTokens: options.maxTokens ?? config.maxTokens,
    };

    // Set provider-specific URLs
    if (provider === "lmstudio") {
      llmConfig.apiUrl = config.lmstudio.url;
    } else if (provider === "ollama") {
      llmConfig.apiUrl = config.ollama.url;
    } else if (provider === "openai") {
      llmConfig.apiUrl = config.openai.url;
      llmConfig.apiKey = config.openai.apiKey || Deno.env.get("OPENAI_API_KEY");
    } else if (provider === "mammoth") {
      llmConfig.apiUrl = config.mammoth.url;
      llmConfig.apiKey = config.mammoth.apiKey || Deno.env.get("MAMMOTH_API_KEY");
    }

    const response = await llmManager.chat(
      [{ role: "user", content: prompt }],
      llmConfig
    );

    stopLoading?.();

    showResponse(response.content, response.model, response.duration);

    if (options.saveToObsidian && config.obsidianVaultPath) {
      const { ObsidianVault } = await import("../obsidian/vault.ts");
      const vault = new ObsidianVault(config.obsidianVaultPath);
      const filepath = await vault.saveNote({
        title: prompt.slice(0, 50),
        content: response.content,
        folder: "Atlas-Responses",
        tags: ["atlas", provider],
      });
      console.log(`Saved to Obsidian: ${filepath}`);
    }
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    showError(`Ask failed: ${message}`);
    Deno.exit(1);
  }
}
