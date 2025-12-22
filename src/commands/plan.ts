/**
 * Plan Command
 * Hierarchical task decomposition and planning
 */

import { llmManager } from "../llms/manager.ts";
import type { AtlasConfig } from "../config/index.ts";
import { showError, showLoading, showSuccess, showInfo } from "../ui/index.ts";
import type { LLMConfig } from "../llms/types.ts";
import { cyan, bold, gray } from "https://deno.land/std@0.208.0/fmt/colors.ts";

interface PlanTask {
  id: string;
  title: string;
  description: string;
  estimatedTime?: string;
  priority: "high" | "medium" | "low";
  subtasks?: PlanTask[];
  completed: boolean;
}

interface ProjectPlan {
  title: string;
  description: string;
  scope: string;
  tasks: PlanTask[];
  estimatedTotalTime: string;
}

export interface PlanOptions {
  provider?: string;
  model?: string;
  depth?: number; // How many levels of subtasks
  saveToObsidian?: boolean;
}

export async function planCommand(
  description: string,
  config: AtlasConfig,
  options: PlanOptions = {}
): Promise<void> {
  const provider = options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const depth = options.depth || 2;

  try {
    showInfo(`📋 Creating project plan for: "${description}"`);
    console.log();

    const stop = showLoading("Generating plan...");

    const llmConfig: Partial<LLMConfig> = {
      provider: provider as any,
      model,
    };

    if (provider === "lmstudio") {
      llmConfig.apiUrl = config.lmstudio.url;
    } else if (provider === "ollama") {
      llmConfig.apiUrl = config.ollama.url;
    }

    const prompt = `You are an expert project manager. Create a detailed project plan for:

Project: "${description}"

Provide a JSON response with this exact structure (no markdown):
{
  "title": "Project name",
  "description": "What will be delivered",
  "scope": "Boundaries and limitations",
  "estimatedTotalTime": "e.g. 2 weeks",
  "tasks": [
    {
      "id": "1",
      "title": "Phase/Task title",
      "description": "What needs to be done",
      "priority": "high|medium|low",
      "estimatedTime": "e.g. 2 days",
      "subtasks": [
        {
          "id": "1.1",
          "title": "Subtask",
          "description": "Details",
          "priority": "medium",
          "estimatedTime": "1 day"
        }
      ]
    }
  ]
}

Make the plan hierarchical with ${depth} levels of detail.`;

    const response = await llmManager.chat(
      [{ role: "user", content: prompt }],
      llmConfig
    );

    stop?.();

    let plan: ProjectPlan;
    try {
      plan = JSON.parse(response.content);
    } catch {
      showError("Failed to parse plan response");
      Deno.exit(1);
    }

    // Display the plan
    console.log();
    displayPlan(plan);

    // Generate checklist format
    const checklist = generateChecklist(plan);

    if (options.saveToObsidian && config.obsidianVaultPath) {
      const { ObsidianVault } = await import("../obsidian/vault.ts");
      const vault = new ObsidianVault(config.obsidianVaultPath);

      const filepath = await vault.saveNote({
        title: `Plan: ${plan.title}`,
        content: `# ${plan.title}

**Description:** ${plan.description}

**Scope:** ${plan.scope}

**Estimated Total Time:** ${plan.estimatedTotalTime}

## Timeline

${plan.tasks
  .map(t => `- **[${t.priority.toUpperCase()}]** ${t.title} (~${t.estimatedTime})`)
  .join("\n")}

## Detailed Checklist

${checklist}
`,
        folder: "Atlas-Plans",
        tags: ["atlas", "plan", plan.title.toLowerCase()],
      });

      showSuccess(`Plan saved to Obsidian: ${filepath}`);
    }
  } catch (error) {
    showError(
      `Plan creation failed: ${error instanceof Error ? error.message : String(error)}`
    );
    Deno.exit(1);
  }
}

function displayPlan(plan: ProjectPlan): void {
  console.log(bold(cyan(`📋 ${plan.title}`)));
  console.log(gray(plan.description));
  console.log();
  console.log(`Scope: ${plan.scope}`);
  console.log(`Estimated Time: ${plan.estimatedTotalTime}`);
  console.log();
  console.log(bold("Tasks:"));
  console.log();

  plan.tasks.forEach((task, i) => {
    const prioritySymbol =
      task.priority === "high"
        ? "🔴"
        : task.priority === "medium"
          ? "🟡"
          : "🟢";
    console.log(
      `${i + 1}. ${prioritySymbol} ${bold(task.title)} (${task.estimatedTime})`
    );
    console.log(`   ${gray(task.description)}`);

    if (task.subtasks && task.subtasks.length > 0) {
      task.subtasks.forEach((sub, j) => {
        console.log(`   ${j + 1}.${i + 1} ○ ${sub.title} (~${sub.estimatedTime})`);
      });
    }
    console.log();
  });
}

function generateChecklist(plan: ProjectPlan): string {
  const items: string[] = [];

  plan.tasks.forEach((task, i) => {
    items.push(`- [ ] **${task.title}** (~${task.estimatedTime})`);
    items.push(`  ${task.description}`);

    if (task.subtasks && task.subtasks.length > 0) {
      task.subtasks.forEach(sub => {
        items.push(`  - [ ] ${sub.title} (~${sub.estimatedTime})`);
        items.push(`    ${sub.description}`);
      });
    }
  });

  return items.join("\n");
}
