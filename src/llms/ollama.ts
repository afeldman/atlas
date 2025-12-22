/**
 * Ollama Provider
 * Supports Ollama local inference
 */

import type { ChatMessage, ChatResponse, LLMConfig, LLMProvider } from "./types.ts";

export class OllamaProvider implements LLMProvider {
  name = "ollama";
  apiUrl: string;
  model: string;
  temperature: number;
  maxTokens: number;

  constructor(config: Partial<LLMConfig> = {}) {
    this.apiUrl = config.apiUrl || "http://localhost:11434";
    this.model = config.model || "mistral:latest";
    this.temperature = config.temperature ?? 0.7;
    this.maxTokens = config.maxTokens ?? 2000;
  }

  async isAvailable(): Promise<boolean> {
    try {
      const response = await fetch(`${this.apiUrl}/api/tags`, {
        signal: AbortSignal.timeout(5000),
      });
      return response.ok;
    } catch {
      return false;
    }
  }

  async chat(messages: ChatMessage[], config?: Partial<LLMConfig>): Promise<ChatResponse> {
    const startTime = Date.now();
    const model = config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;

    // Convert messages to prompt format for Ollama
    const prompt = messages
      .map(m => `${m.role}: ${m.content}`)
      .join("\n");

    const response = await fetch(`${this.apiUrl}/api/generate`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        model,
        prompt,
        temperature,
        stream: false,
      }),
    });

    if (!response.ok) {
      throw new Error(`Ollama error: ${response.status} ${response.statusText}`);
    }

    const data = await response.json();
    const duration = Date.now() - startTime;

    return {
      content: data.response || "",
      model,
      duration,
    };
  }

  async generateText(prompt: string): Promise<string> {
    const response = await this.chat([
      { role: "user", content: prompt },
    ]);
    return response.content;
  }
}
