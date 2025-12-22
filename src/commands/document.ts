/**
 * Document Command
 * Auto-generates project documentation and optionally enhances with AI
 */

import { autoDocumentProject, formatProjectDocumentation } from "../mcp/docs.ts";
import { llmManager } from "../llms/manager.ts";
import type { AtlasConfig } from "../config/index.ts";
import {
  showLoading,
  showSuccess,
  showError,
  showInfo,
} from "../ui/index.ts";
import type { LLMConfig } from "../llms/types.ts";
import { cyan, bold } from "https://deno.land/std@0.208.0/fmt/colors.ts";

export interface DocumentOptions {
  provider?: string;
  model?: string;
  enhance?: boolean;
  outputDir?: string;
}

export async function documentCommand(
  projectRoot: string,
  config: AtlasConfig,
  options: DocumentOptions = {},
): Promise<void> {
  const provider = options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const enhance = options.enhance !== false;
  const outputDir = options.outputDir || "./docs";

  try {
    showInfo("📚 Starting project documentation generation...");
    console.log();

    // Step 1: Auto-generate documentation
    const docStop = showLoading("Scanning project files...");
    const projectDocs = await autoDocumentProject(projectRoot);
    docStop?.();

    showSuccess("Auto-documentation generated");
    console.log();

    // Step 2: Save base documentation
    const baseDocPath = `${outputDir}/AUTO_GENERATED.md`;
    const fileStop = showLoading(`Saving to ${baseDocPath}...`);
    await Deno.mkdir(outputDir, { recursive: true });
    await Deno.writeTextFile(baseDocPath, projectDocs);
    fileStop?.();

    showSuccess(`Saved base documentation to ${baseDocPath}`);
    console.log();

    // Step 3: Optionally enhance with AI
    if (enhance) {
      console.log(`${cyan("Step 2/2")} - Enhancing with AI...`);

      const enhanceStop = showLoading("Enhancing documentation...");

      const llmConfig: Partial<LLMConfig> = {
        provider: provider as any,
        model: model,
      };

      if (provider === "lmstudio") {
        llmConfig.apiUrl = config.lmstudio.url;
      } else if (provider === "ollama") {
        llmConfig.apiUrl = config.ollama.url;
      } else if (provider === "openai") {
        llmConfig.apiUrl = config.openai.url;
        llmConfig.apiKey = config.openai.apiKey || Deno.env.get("OPENAI_API_KEY");
      } else if (provider === "mammoth") {
        llmConfig.apiUrl = config.mammoth.url;
        llmConfig.apiKey =
          config.mammoth.apiKey || Deno.env.get("MAMMOTH_API_KEY");
      }

      const enhancementPrompt = `You are a technical documentation expert. Here is auto-generated documentation for a project:

${projectDocs}

Please enhance this documentation by:
1. Adding an overall architecture overview
2. Explaining the purpose of each module
3. Adding usage examples where appropriate
4. Clarifying complex functions
5. Organizing into logical sections

Provide the enhanced documentation in markdown format.`;

      const response = await llmManager.chat(
        [{ role: "user", content: enhancementPrompt }],
        llmConfig,
      );

      enhanceStop?.();

      // Save enhanced documentation
      const enhancedDocPath = `${outputDir}/DOCUMENTATION.md`;
      const saveStop = showLoading(`Saving enhanced docs to ${enhancedDocPath}...`);
      await Deno.writeTextFile(enhancedDocPath, response.content);
      saveStop?.();

      showSuccess(`Enhanced documentation saved to ${enhancedDocPath}`);
    }

    console.log();
    console.log("═".repeat(50));
    console.log(cyan(bold("DOCUMENTATION COMPLETE")));
    console.log("═".repeat(50));
    console.log();
    console.log(
      `✅ Documentation files created in ${outputDir}/`,
    );
    if (enhance) {
      console.log(
        `📄 ${outputDir}/AUTO_GENERATED.md - Auto-generated docs`,
      );
      console.log(
        `📄 ${outputDir}/DOCUMENTATION.md - AI-enhanced docs`,
      );
    } else {
      console.log(
        `📄 ${outputDir}/AUTO_GENERATED.md - Base documentation`,
      );
    }
    console.log();
  } catch (error) {
    showError(
      `Documentation failed: ${error instanceof Error ? error.message : String(error)}`,
    );
    Deno.exit(1);
  }
}
