/**
 * Docker MCP Client
 * HTTP client for Atlas MCP Server running in Docker
 */

import type { ToolResult } from "./types.ts";
import { llmManager } from "../llms/manager.ts";
import type { LLMConfig, ChatMessage } from "../llms/types.ts";

export interface DockerMCPConfig {
  serverUrl: string; // e.g., "http://localhost:8000"
}

export class DockerMCPClient {
  private serverUrl: string;
  private maxIterations: number;

  constructor(config: DockerMCPConfig, maxIterations = 15) {
    this.serverUrl = config.serverUrl;
    this.maxIterations = maxIterations;
  }

  /**
   * Check if MCP server is available
   */
  async isAvailable(): Promise<boolean> {
    try {
      const response = await fetch(this.serverUrl, {
        signal: AbortSignal.timeout(2000),
      });
      return response.ok;
    } catch {
      return false;
    }
  }

  /**
   * Get available tools from server
   */
  async getTools(): Promise<any[]> {
    const response = await fetch(`${this.serverUrl}/tools`);
    if (!response.ok) {
      throw new Error(`Failed to get tools: ${response.statusText}`);
    }
    const data = await response.json();
    return data.tools || [];
  }

  /**
   * Execute a tool via HTTP
   */
  async executeTool(call: {
    name: string;
    input: Record<string, unknown>;
  }): Promise<ToolResult> {
    try {
      const response = await fetch(`${this.serverUrl}/execute`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          name: call.name,
          input: call.input,
        }),
      });

      if (!response.ok) {
        const error = await response.text();
        return {
          isError: true,
          content: `HTTP ${response.status}: ${error}`,
        };
      }

      const result = await response.json();
      return {
        isError: result.isError || false,
        content: result.content || "",
      };
    } catch (error) {
      return {
        isError: true,
        content: `Failed to execute tool: ${
          error instanceof Error ? error.message : String(error)
        }`,
      };
    }
  }

  /**
   * Run agent with Docker MCP tools
   */
  async runAgent(
    goal: string,
    llmConfig: Partial<LLMConfig>,
    systemPrompt?: string,
  ): Promise<string> {
    const messages: ChatMessage[] = [];

    if (systemPrompt) {
      messages.push({ role: "system", content: systemPrompt });
    }

    messages.push({ role: "user", content: goal });

    let iteration = 0;
    while (iteration < this.maxIterations) {
      iteration++;

      // Ask LLM
      const response = await llmManager.chat(messages, llmConfig);
      const assistantMessage = response.content;
      messages.push({ role: "assistant", content: assistantMessage });

      // Parse tool calls
      const toolCalls = this.parseToolCalls(assistantMessage);
      if (toolCalls.length === 0) {
        // No more tool calls, return final response
        return assistantMessage;
      }

      // Execute tools via HTTP
      let hasError = false;
      const results: string[] = [];
      for (const call of toolCalls) {
        const result = await this.executeTool(call);
        results.push(
          `Tool: ${call.name}\nResult: ${result.content}${
            result.isError ? " (ERROR)" : ""
          }`,
        );
        if (result.isError) hasError = true;
      }

      // Add results back to conversation
      const toolResultsMessage =
        `Tool execution results:\n\n${results.join("\n\n")}`;
      messages.push({ role: "user", content: toolResultsMessage });

      if (!hasError && toolCalls.length > 0) {
        // Successfully executed tools, continue loop
        continue;
      }
    }

    return `Max iterations (${this.maxIterations}) reached.`;
  }

  private parseToolCalls(
    text: string,
  ): Array<{ name: string; input: Record<string, unknown> }> {
    const calls: Array<{ name: string; input: Record<string, unknown> }> = [];

    // Try multiple parsing strategies

    // 1. JSON code blocks
    const codeBlockRegex = /```(?:json)?\s*([\s\S]*?)```/g;
    let match;
    while ((match = codeBlockRegex.exec(text)) !== null) {
      try {
        const json = JSON.parse(match[1]);
        if (json.tool && json.input) {
          calls.push({ name: json.tool, input: json.input });
        } else if (json.name && json.input) {
          calls.push({ name: json.name, input: json.input });
        }
      } catch {
        // Invalid JSON, skip
      }
    }

    // 2. Inline JSON {tool: "...", input: {...}}
    const inlineJsonRegex = /\{[\s\S]*?"(?:tool|name)"[\s\S]*?\}/g;
    const matches = text.matchAll(inlineJsonRegex);
    for (const m of matches) {
      try {
        const json = JSON.parse(m[0]);
        if (
          (json.tool || json.name) && json.input &&
          !calls.some((c) => c.name === (json.tool || json.name))
        ) {
          calls.push({ name: json.tool || json.name, input: json.input });
        }
      } catch {
        // Skip
      }
    }

    // 3. Natural language patterns (fallback for simple cases)
    if (calls.length === 0) {
      // Look for patterns like "read file X" or "write to file Y"
      const readPattern =
        /(?:read|open|check|view|examine)\s+(?:the\s+)?file[s]?\s+[`"]?([^\s`"]+)[`"]?/gi;
      let rm;
      while ((rm = readPattern.exec(text)) !== null) {
        const path = rm[1];
        calls.push({ name: "read_file", input: { path } });
      }

      const writePattern =
        /(?:create|write|add|generate)\s+(?:a\s+)?(?:file|document|doc)\s+(?:at|to|in)\s+[`"]?([^\s`"]+)[`"]?/gi;
      let wm;
      while ((wm = writePattern.exec(text)) !== null) {
        const path = wm[1];
        calls.push({
          name: "write_file",
          input: {
            path,
            content: `Auto-generated by agent: ${new Date().toISOString()}`,
          },
        });
      }

      const listPattern =
        /(?:list|find|show|display)\s+(?:all\s+)?(?:files|directory|dir)\s+(?:in|at|from)\s+[`"]?([^\s`"]+)[`"]?/gi;
      let lm;
      while ((lm = listPattern.exec(text)) !== null) {
        const path = lm[1];
        calls.push({ name: "list_files", input: { path } });
      }
    }

    return calls;
  }
}
