/**
 * MCP Server for Atlas
 * Provides tools for agents: file I/O, shell execution
 */

import type { 
  Tool, 
  ToolCall, 
  ToolResult 
} from "./types.ts";

export class MCPServer {
  private tools: Map<string, Tool> = new Map();
  private workingDir: string;

  constructor(workingDir: string = Deno.cwd()) {
    this.workingDir = workingDir;
    this.registerTools();
  }

  private registerTools(): void {
    // read_file: read any file
    this.tools.set("read_file", {
      name: "read_file",
      description: "Read the contents of a file",
      inputSchema: {
        type: "object",
        properties: {
          path: { type: "string", description: "File path (relative or absolute)" },
        },
        required: ["path"],
      },
    });

    // write_file: create or update a file
    this.tools.set("write_file", {
      name: "write_file",
      description: "Write or create a file with given content",
      inputSchema: {
        type: "object",
        properties: {
          path: { type: "string", description: "File path" },
          content: { type: "string", description: "File content" },
        },
        required: ["path", "content"],
      },
    });

    // list_files: list directory contents
    this.tools.set("list_files", {
      name: "list_files",
      description: "List files and directories in a path",
      inputSchema: {
        type: "object",
        properties: {
          path: { type: "string", description: "Directory path (default: current dir)" },
        },
        required: [],
      },
    });

    // run_command: execute shell command
    this.tools.set("run_command", {
      name: "run_command",
      description: "Run a shell command and return output",
      inputSchema: {
        type: "object",
        properties: {
          command: { type: "string", description: "Shell command to execute" },
          cwd: { type: "string", description: "Working directory (optional)" },
        },
        required: ["command"],
      },
    });

    // read_git: get git status/log
    this.tools.set("read_git", {
      name: "read_git",
      description: "Run git commands (status, log, diff, etc.)",
      inputSchema: {
        type: "object",
        properties: {
          command: { type: "string", description: "Git subcommand (status, log, diff, etc.)" },
        },
        required: ["command"],
      },
    });
  }

  getTools(): Tool[] {
    return Array.from(this.tools.values());
  }

  async executeTool(call: ToolCall): Promise<ToolResult> {
    const tool = this.tools.get(call.name);
    if (!tool) {
      return { isError: true, content: `Tool not found: ${call.name}` };
    }

    try {
      switch (call.name) {
        case "read_file":
          return await this.toolReadFile(call.input as { path: string });
        case "write_file":
          return await this.toolWriteFile(call.input as { path: string; content: string });
        case "list_files":
          return await this.toolListFiles(call.input as { path?: string });
        case "run_command":
          return await this.toolRunCommand(call.input as { command: string; cwd?: string });
        case "read_git":
          return await this.toolReadGit(call.input as { command: string });
        default:
          return { isError: true, content: `Unknown tool: ${call.name}` };
      }
    } catch (error) {
      const msg = error instanceof Error ? error.message : String(error);
      return { isError: true, content: `Error: ${msg}` };
    }
  }

  private async toolReadFile(input: { path: string }): Promise<ToolResult> {
    try {
      const fullPath = this.resolvePath(input.path);
      const content = await Deno.readTextFile(fullPath);
      return { isError: false, content };
    } catch (e) {
      return { isError: true, content: `Failed to read ${input.path}: ${e}` };
    }
  }

  private async toolWriteFile(input: { path: string; content: string }): Promise<ToolResult> {
    try {
      const fullPath = this.resolvePath(input.path);
      const dir = fullPath.substring(0, fullPath.lastIndexOf("/"));
      await Deno.mkdir(dir, { recursive: true });
      await Deno.writeTextFile(fullPath, input.content);
      return { isError: false, content: `Wrote ${input.path}` };
    } catch (e) {
      return { isError: true, content: `Failed to write ${input.path}: ${e}` };
    }
  }

  private async toolListFiles(input: { path?: string }): Promise<ToolResult> {
    try {
      const dir = input.path ? this.resolvePath(input.path) : this.workingDir;
      const entries = await Deno.readDir(dir);
      const files: string[] = [];
      for await (const entry of entries) {
        files.push(`${entry.name}${entry.isDirectory ? "/" : ""}`);
      }
      return { isError: false, content: files.join("\n") };
    } catch (e) {
      return { isError: true, content: `Failed to list ${input.path || "."}: ${e}` };
    }
  }

  private async toolRunCommand(input: { command: string; cwd?: string }): Promise<ToolResult> {
    try {
      const cmd = input.command.split(" ");
      const process = new Deno.Command(cmd[0], {
        args: cmd.slice(1),
        cwd: input.cwd || this.workingDir,
        stdout: "piped",
        stderr: "piped",
      });
      const result = await process.output();
      const stdout = new TextDecoder().decode(result.stdout);
      const stderr = new TextDecoder().decode(result.stderr);
      const output = stdout + (stderr ? `\nStderr: ${stderr}` : "");
      return { isError: result.code !== 0, content: output };
    } catch (e) {
      return { isError: true, content: `Failed to run ${input.command}: ${e}` };
    }
  }

  private async toolReadGit(input: { command: string }): Promise<ToolResult> {
    return this.toolRunCommand({ command: `git ${input.command}` });
  }

  private resolvePath(path: string): string {
    if (path.startsWith("/")) return path;
    return `${this.workingDir}/${path}`.replace(/\/+/g, "/");
  }
}
