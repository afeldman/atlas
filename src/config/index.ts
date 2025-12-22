/**
 * Configuration Management
 * Loads config from ~/.config/atlas/config.yaml or env vars
 */

import { parse as parseYaml } from "https://deno.land/std@0.208.0/yaml/mod.ts";

export interface AtlasConfig {
  defaultProvider: "lmstudio" | "ollama" | "openai" | "mammoth" | "gemini" | "deepseek";
  defaultModel: string;
  lmstudio: {
    url: string;
  };
  ollama: {
    url: string;
  };
  openai: {
    apiKey: string;
    url: string;
  };
  mammoth: {
    apiKey: string;
    url: string;
  };
  mcp: {
    serverUrl: string;
    enabled: boolean;
  };
  obsidianVaultPath?: string;
  dbDir: string;
  temperature: number;
  maxTokens: number;
}

const DEFAULT_CONFIG: AtlasConfig = {
  defaultProvider: "lmstudio",
  defaultModel: "deepseek-coder-33b-instruct",
  lmstudio: {
    url: "http://127.0.0.1:1234",
  },
  ollama: {
    url: "http://localhost:11434",
  },
  openai: {
    apiKey: "",
    url: "https://api.openai.com/v1",
  },
  mammoth: {
    apiKey: "",
    url: "https://api.mammouth.ai/v1",
  },
  mcp: {
    serverUrl: "http://localhost:8000",
    enabled: false,
  },
  obsidianVaultPath: undefined,
  dbDir: ".atlas",
  temperature: 0.7,
  maxTokens: 2000,
};

export async function loadConfig(): Promise<AtlasConfig> {
  const configHome = Deno.env.get("ATLAS_CONFIG") ||
    `${Deno.env.get("HOME")}/.config/atlas`;
  const configPath = `${configHome}/config.yaml`;

  try {
    const content = await Deno.readTextFile(configPath);
    const parsed = parseYaml(content) as Partial<AtlasConfig>;
    return { ...DEFAULT_CONFIG, ...parsed };
  } catch {
    // Config file not found, use defaults
    return DEFAULT_CONFIG;
  }
}

export async function saveConfig(config: AtlasConfig): Promise<void> {
  const configHome = Deno.env.get("ATLAS_CONFIG") ||
    `${Deno.env.get("HOME")}/.config/atlas`;

  try {
    await Deno.mkdir(configHome, { recursive: true });
  } catch {
    // Directory already exists
  }

  const configPath = `${configHome}/config.yaml`;
  const yaml = `defaultProvider: ${config.defaultProvider}
defaultModel: ${config.defaultModel}
lmstudio:
  url: ${config.lmstudio.url}
ollama:
  url: ${config.ollama.url}
obsidianVaultPath: ${config.obsidianVaultPath || ""}
dbDir: ${config.dbDir}
temperature: ${config.temperature}
maxTokens: ${config.maxTokens}
`;
  await Deno.writeTextFile(configPath, yaml);
}
