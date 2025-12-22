/**
 * LLM Provider Manager
 * Manages multiple LLM providers and routing
 */

import type { ChatMessage, ChatResponse, LLMConfig, LLMProvider } from "./types.ts";
import { LMStudioProvider } from "./lmstudio.ts";
import { OllamaProvider } from "./ollama.ts";
import { OpenAIProvider, MammothProvider } from "./openai.ts";

export class LLMManager {
  private providers: Map<string, LLMProvider> = new Map();
  private defaultProvider: string = "lmstudio";

  constructor() {
    this.registerProvider("lmstudio", new LMStudioProvider());
    this.registerProvider("ollama", new OllamaProvider());
    this.registerProvider("openai", new OpenAIProvider());
    this.registerProvider("mammoth", new MammothProvider());
  }

  registerProvider(name: string, provider: LLMProvider): void {
    this.providers.set(name, provider);
  }

  getProvider(name?: string): LLMProvider | null {
    const providerName = name || this.defaultProvider;
    return this.providers.get(providerName) || null;
  }

  setDefaultProvider(name: string): void {
    if (this.providers.has(name)) {
      this.defaultProvider = name;
    }
  }

  async getAvailableProviders(): Promise<string[]> {
    const available: string[] = [];
    for (const [name, provider] of this.providers) {
      if (await provider.isAvailable()) {
        available.push(name);
      }
    }
    return available;
  }

  async chat(
    messages: ChatMessage[],
    config?: Partial<LLMConfig>
  ): Promise<ChatResponse> {
    const provider = this.getProvider(config?.provider);
    if (!provider) {
      throw new Error(`Provider "${config?.provider}" not found`);
    }
    return provider.chat(messages, config);
  }

  async generateText(prompt: string, provider?: string): Promise<string> {
    const p = this.getProvider(provider);
    if (!p) {
      throw new Error(`Provider "${provider}" not found`);
    }
    return p.generateText(prompt);
  }
}

export const llmManager = new LLMManager();
