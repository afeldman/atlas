/**
 * LMStudio Provider
 * Supports OpenAI-compatible API
 */

import type { ChatMessage, ChatResponse, LLMConfig, LLMProvider } from "./types.ts";

export class LMStudioProvider implements LLMProvider {
  name = "lmstudio";
  apiUrl: string;
  model: string;
  temperature: number;
  maxTokens: number;

  constructor(config: Partial<LLMConfig> = {}) {
    this.apiUrl = config.apiUrl || "http://127.0.0.1:1234";
    this.model = config.model || "deepseek-coder-33b-instruct";
    this.temperature = config.temperature ?? 0.7;
    this.maxTokens = config.maxTokens ?? 2000;
  }

  async isAvailable(): Promise<boolean> {
    try {
      const response = await fetch(`${this.apiUrl}/v1/models`, {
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
    const maxTokens = config?.maxTokens ?? this.maxTokens;

    const response = await fetch(`${this.apiUrl}/v1/chat/completions`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        model,
        messages,
        temperature,
        max_tokens: maxTokens,
      }),
    });

    if (!response.ok) {
      throw new Error(
        `LMStudio error: ${response.status} ${response.statusText}`
      );
    }

    const data = await response.json();
    const duration = Date.now() - startTime;

    return {
      content: data.choices[0]?.message?.content || "",
      model,
      inputTokens: data.usage?.prompt_tokens,
      outputTokens: data.usage?.completion_tokens,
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
