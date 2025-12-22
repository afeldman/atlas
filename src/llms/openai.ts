/**
 * OpenAI Provider
 * Supports GPT-4, GPT-3.5, and Claude via Mammoth
 */

import type { ChatMessage, ChatResponse, LLMConfig, LLMProvider } from "./types.ts";

export class OpenAIProvider implements LLMProvider {
  name = "openai";
  apiUrl: string;
  apiKey: string;
  model: string;
  temperature: number;
  maxTokens: number;

  constructor(config: Partial<LLMConfig> = {}) {
    this.apiUrl = config.apiUrl || "https://api.openai.com/v1";
    this.apiKey = config.apiKey || Deno.env.get("OPENAI_API_KEY") || "";
    this.model = config.model || "gpt-4";
    this.temperature = config.temperature ?? 0.7;
    this.maxTokens = config.maxTokens ?? 2000;
  }

  async isAvailable(): Promise<boolean> {
    if (!this.apiKey) {
      return false;
    }
    try {
      const response = await fetch(`${this.apiUrl}/models`, {
        headers: {
          "Authorization": `Bearer ${this.apiKey}`,
        },
        signal: AbortSignal.timeout(5000),
      });
      return response.ok;
    } catch {
      return false;
    }
  }

  async chat(messages: ChatMessage[], config?: Partial<LLMConfig>): Promise<ChatResponse> {
    if (!this.apiKey) {
      throw new Error("OpenAI API key not configured. Set OPENAI_API_KEY environment variable");
    }

    const startTime = Date.now();
    const model = config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;
    const maxTokens = config?.maxTokens ?? this.maxTokens;

    const response = await fetch(`${this.apiUrl}/chat/completions`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Authorization": `Bearer ${this.apiKey}`,
      },
      body: JSON.stringify({
        model,
        messages,
        temperature,
        max_tokens: maxTokens,
      }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(
        `OpenAI error: ${response.status} - ${error.error?.message || response.statusText}`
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

/**
 * Mammoth Provider
 * Uses Mammoth's OpenAI-compatible API for Claude
 */
export class MammothProvider implements LLMProvider {
  name = "mammoth";
  apiUrl: string;
  apiKey: string;
  model: string;
  temperature: number;
  maxTokens: number;

  constructor(config: Partial<LLMConfig> = {}) {
    this.apiUrl = config.apiUrl || "https://api.mammouth.ai/v1";
    this.apiKey = config.apiKey || Deno.env.get("MAMMOTH_API_KEY") || "";
    this.model = config.model || "claude-3.5-sonnet";
    this.temperature = config.temperature ?? 0.7;
    this.maxTokens = config.maxTokens ?? 2000;
  }

  async isAvailable(): Promise<boolean> {
    if (!this.apiKey) {
      return false;
    }
    try {
      const response = await fetch(`${this.apiUrl}/models`, {
        headers: {
          "Authorization": `Bearer ${this.apiKey}`,
        },
        signal: AbortSignal.timeout(5000),
      });
      return response.ok;
    } catch {
      return false;
    }
  }

  async chat(messages: ChatMessage[], config?: Partial<LLMConfig>): Promise<ChatResponse> {
    if (!this.apiKey) {
      throw new Error("Mammoth API key not configured. Set MAMMOTH_API_KEY environment variable");
    }

    const startTime = Date.now();
    const model = config?.model || this.model;
    const temperature = config?.temperature ?? this.temperature;
    const maxTokens = config?.maxTokens ?? this.maxTokens;

    const response = await fetch(`${this.apiUrl}/chat/completions`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Authorization": `Bearer ${this.apiKey}`,
      },
      body: JSON.stringify({
        model,
        messages,
        temperature,
        max_tokens: maxTokens,
      }),
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(
        `Mammoth error: ${response.status} - ${error.error?.message || response.statusText}`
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
