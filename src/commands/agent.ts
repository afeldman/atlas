/**
 * Agent Command
 * Multi-step reasoning with task decomposition and MCP tool integration
 */

import { llmManager } from "../llms/manager.ts";
import { MCPClient } from "../mcp/client.ts";
import { DockerMCPClient } from "../mcp/docker-client.ts";
import { autoDocumentProject } from "../mcp/docs.ts";
import type { AtlasConfig } from "../config/index.ts";
import {
  showResponse,
  showError,
  showLoading,
  showSuccess,
  showInfo,
} from "../ui/index.ts";
import type { LLMConfig } from "../llms/types.ts";
import { cyan, bold, gray } from "https://deno.land/std@0.208.0/fmt/colors.ts";

interface Task {
  id: number;
  title: string;
  description: string;
  status: "pending" | "in-progress" | "completed";
  subtasks?: Task[];
}

interface Plan {
  goal: string;
  tasks: Task[];
  reasoning: string;
}

export interface AgentOptions {
  provider?: string;
  model?: string;
  maxSteps?: number;
  saveToObsidian?: boolean;
  useMCP?: boolean;  // Use MCP tools for execution
  useDockerMCP?: boolean; // Use Docker MCP server instead of local
}

export async function agentCommand(
  goal: string,
  config: AtlasConfig,
  options: AgentOptions = {}
): Promise<void> {
  const provider = options.provider || config.defaultProvider;
  const model = options.model || config.defaultModel;
  const useMCP = options.useMCP === true;

  try {
    showInfo(`🎯 Agent Goal: "${goal}"`);
    console.log();

    // Use MCP-based agent if enabled
    if (useMCP) {
      await runMCPAgent(goal, config, { 
        provider, 
        model,
        useDockerMCP: options.useDockerMCP 
      });
      return;
    }

    // Original task-decomposition agent
    const maxSteps = options.maxSteps || 5;

    // Step 1: Decompose the task
    console.log(
      `${cyan("Step 1/3")} - Planning: Breaking down the task...`
    );
    const stop1 = showLoading("Analyzing goal...");

    const plan = await decomposeTask(goal, config, { provider, model });
    stop1?.();

    showSuccess(`Created plan with ${plan.tasks.length} main tasks`);
    console.log();

    // Display plan
    displayPlan(plan);
    console.log();

    // Step 2: Execute tasks
    console.log(`${cyan("Step 2/3")} - Executing: Working through tasks...`);
    for (let i = 0; i < Math.min(maxSteps, plan.tasks.length); i++) {
      const task = plan.tasks[i];
      console.log();
      console.log(`  Task ${i + 1}/${plan.tasks.length}: ${task.title}`);

      const stop2 = showLoading(
        `Executing: ${task.description.slice(0, 40)}...`
      );

      try {
        const result = await executeTask(task, config, {
          provider,
          model,
        });
        stop2?.();
        showSuccess(`Completed: ${result.slice(0, 60)}...`);
        task.status = "completed";
      } catch (error) {
        stop2?.();
        showError(
          `Failed: ${error instanceof Error ? error.message : String(error)}`
        );
        task.status = "pending";
      }
    }

    console.log();
    console.log(`${cyan("Step 3/3")} - Summarizing results...`);

    const stop3 = showLoading("Generating summary...");
    const summary = await summarizeResults(plan, config, {
      provider,
      model,
    });
    stop3?.();

    console.log();
    console.log("═".repeat(50));
    console.log(cyan(bold("AGENT SUMMARY")));
    console.log("═".repeat(50));
    console.log(summary);
    console.log();

    if (options.saveToObsidian && config.obsidianVaultPath) {
      const { ObsidianVault } = await import("../obsidian/vault.ts");
      const vault = new ObsidianVault(config.obsidianVaultPath);
      const filepath = await vault.saveNote({
        title: `Agent: ${goal.slice(0, 30)}`,
        content: `# Agent Execution

**Goal:** ${goal}

## Plan
${plan.tasks
  .map(
    (t, i) =>
      `- [ ] ${i + 1}. **${t.title}** - ${t.description}`
  )
  .join("\n")}

## Summary
${summary}
`,
        folder: "Atlas-Agent",
        tags: ["atlas", "agent", provider],
      });
      showSuccess(`Saved to Obsidian: ${filepath}`);
    }
  } catch (error) {
    showError(
      `Agent failed: ${error instanceof Error ? error.message : String(error)}`
    );
    Deno.exit(1);
  }
}

async function decomposeTask(
  goal: string,
  config: AtlasConfig,
  options: { provider: string; model: string }
): Promise<Plan> {
  const prompt = `You are an expert project manager. Break down this goal into 3-5 concrete, actionable tasks:

Goal: "${goal}"

Respond with ONLY a JSON object (no markdown, no extra text) with this exact format:
{
  "reasoning": "brief explanation of your approach",
  "tasks": [
    {
      "id": 1,
      "title": "Task title",
      "description": "What needs to be done"
    }
  ]
}`;

  const llmConfig: Partial<LLMConfig> = {
    provider: options.provider as any,
    model: options.model,
  };

  if (options.provider === "lmstudio") {
    llmConfig.apiUrl = config.lmstudio.url;
  } else if (options.provider === "ollama") {
    llmConfig.apiUrl = config.ollama.url;
  }

  const response = await llmManager.chat(
    [{ role: "user", content: prompt }],
    llmConfig
  );

  try {
    const parsed = JSON.parse(response.content);
    return {
      goal,
      reasoning: parsed.reasoning || "",
      tasks: (parsed.tasks || []).map((t: any, i: number) => ({
        id: i + 1,
        title: t.title,
        description: t.description,
        status: "pending" as const,
      })),
    };
  } catch {
    // Fallback if JSON parsing fails
    return {
      goal,
      reasoning: "Failed to parse plan, using default strategy",
      tasks: [
        {
          id: 1,
          title: "Research",
          description: "Gather information about the task",
          status: "pending",
        },
        {
          id: 2,
          title: "Plan",
          description: "Create a detailed plan",
          status: "pending",
        },
        {
          id: 3,
          title: "Execute",
          description: "Implement the solution",
          status: "pending",
        },
      ],
    };
  }
}

async function executeTask(
  task: Task,
  config: AtlasConfig,
  options: { provider: string; model: string }
): Promise<string> {
  const prompt = `Execute this task and provide a detailed result:

Task: ${task.title}
Description: ${task.description}

Provide:
1. What was done
2. Key findings or outputs
3. Next steps if needed`;

  const llmConfig: Partial<LLMConfig> = {
    provider: options.provider as any,
    model: options.model,
  };

  if (options.provider === "lmstudio") {
    llmConfig.apiUrl = config.lmstudio.url;
  } else if (options.provider === "ollama") {
    llmConfig.apiUrl = config.ollama.url;
  }

  const response = await llmManager.chat(
    [{ role: "user", content: prompt }],
    llmConfig
  );

  return response.content;
}

async function summarizeResults(
  plan: Plan,
  config: AtlasConfig,
  options: { provider: string; model: string }
): Promise<string> {
  const tasksInfo = plan.tasks
    .map(t => `- ${t.title}: ${t.status}`)
    .join("\n");

  const prompt = `Summarize the results of executing this plan:

Goal: "${plan.goal}"
Reasoning: "${plan.reasoning}"

Completed Tasks:
${tasksInfo}

Provide:
1. Overall progress and success rate
2. Key achievements
3. Remaining challenges or next steps
4. Recommendations`;

  const llmConfig: Partial<LLMConfig> = {
    provider: options.provider as any,
    model: options.model,
  };

  if (options.provider === "lmstudio") {
    llmConfig.apiUrl = config.lmstudio.url;
  } else if (options.provider === "ollama") {
    llmConfig.apiUrl = config.ollama.url;
  }

  const response = await llmManager.chat(
    [{ role: "user", content: prompt }],
    llmConfig
  );

  return response.content;
}

async function runMCPAgent(
  goal: string,
  config: AtlasConfig,
  options: { provider: string; model: string; useDockerMCP?: boolean }
): Promise<void> {
  const useDocker = options.useDockerMCP || config.mcp.enabled;
  const stop = showLoading(useDocker ? "Connecting to Docker MCP..." : "Running MCP agent...");

  const llmConfig: Partial<LLMConfig> = {
    provider: options.provider as any,
    model: options.model,
  };

  if (options.provider === "lmstudio") {
    llmConfig.apiUrl = config.lmstudio.url;
  } else if (options.provider === "ollama") {
    llmConfig.apiUrl = config.ollama.url;
  } else if (options.provider === "openai") {
    llmConfig.apiUrl = config.openai.url;
    llmConfig.apiKey = config.openai.apiKey || Deno.env.get("OPENAI_API_KEY");
  } else if (options.provider === "mammoth") {
    llmConfig.apiUrl = config.mammoth.url;
    llmConfig.apiKey = config.mammoth.apiKey || Deno.env.get("MAMMOTH_API_KEY");
  }

  // Choose MCP client: Docker or Local
  let mcpClient: MCPClient | DockerMCPClient;
  
  if (useDocker) {
    const dockerMCP = new DockerMCPClient(
      { serverUrl: config.mcp.serverUrl },
      15
    );
    
    // Check if Docker MCP is available
    const isAvailable = await dockerMCP.isAvailable();
    if (!isAvailable) {
      stop?.();
      showError(
        `Docker MCP server not available at ${config.mcp.serverUrl}\n` +
        `Start with: docker-compose up mcp-server`
      );
      Deno.exit(1);
    }
    
    mcpClient = dockerMCP;
    stop?.();
    console.log();
    console.log(cyan("🐳 Docker MCP Mode - Using containerized tools"));
    console.log(gray(`Server: ${config.mcp.serverUrl}`));
  } else {
    mcpClient = new MCPClient(Deno.cwd(), 15);
    stop?.();
    console.log();
    console.log(cyan("🔧 Local MCP Mode - Using local tools"));
  }
  
  // Special handling for documentation goals
  const isDocumentationGoal = goal.toLowerCase().includes("document") || goal.toLowerCase().includes("dokument");
  let systemPrompt = `You are a helpful assistant with access to tools for reading files, writing files, listing directories, and running commands. 

Your goal is to accomplish this task: "${goal}"

When you need to perform actions, use the available tools. Format tool calls as JSON in code blocks like:
\`\`\`json
{"tool": "read_file", "input": {"path": "src/main.ts"}}
\`\`\`

Always break down complex tasks into smaller steps and use tools to verify your work.`;

  console.log();

  try {
    // If goal is to document project, first auto-generate documentation
    if (isDocumentationGoal) {
      const docStop = showLoading("Scanning project for auto-documentation...");
      const projectDocs = await autoDocumentProject(Deno.cwd());
      docStop?.();
      
      showSuccess("Auto-documentation generated, now enhancing with AI...");
      
      // Use agent to enhance the documentation
      systemPrompt = `You are a documentation expert. The project documentation has been auto-generated. 
Your task is to enhance and improve it based on the goal: "${goal}"

Use available tools to read key files and refine the documentation. Make sure to:
1. Add architecture diagrams or descriptions
2. Explain key modules and their purpose
3. Document API endpoints or main exports
4. Add usage examples where appropriate
5. Document any special configuration needs

Here's the auto-generated documentation to enhance:

${projectDocs}`;
    }

    const result = await mcpClient.runAgent(goal, llmConfig, systemPrompt);
    console.log();
    console.log("═".repeat(50));
    console.log(cyan(bold("AGENT RESULT")));
    console.log("═".repeat(50));
    console.log(result);
    console.log();
  } catch (error) {
    showError(`MCP agent failed: ${error instanceof Error ? error.message : String(error)}`);
    Deno.exit(1);
  }
}

function displayPlan(plan: Plan): void {
  console.log(`${cyan("📋 Plan:")} ${plan.reasoning}`);
  console.log();
  console.log("Tasks:");
  plan.tasks.forEach((task, i) => {
    console.log(`  ${i + 1}. ${bold(task.title)}`);
    console.log(`     ${gray(task.description)}`);
  });
}
