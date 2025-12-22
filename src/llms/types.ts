/**
 * LLM Provider Types and Interfaces
 */

export interface ChatMessage {
  role: "user" | "assistant" | "system";
  content: string;
}

export interface LLMConfig {
  provider: "lmstudio" | "ollama" | "gemini" | "deepseek";
  model: string;
  apiUrl?: string;
  apiKey?: string;
  temperature?: number;
  maxTokens?: number;
}

export interface ChatResponse {
  content: string;
  model: string;
  inputTokens?: number;
  outputTokens?: number;
  duration?: number;
}

export interface LLMProvider {
  name: string;
  isAvailable(): Promise<boolean>;
  chat(messages: ChatMessage[], config?: Partial<LLMConfig>): Promise<ChatResponse>;
  generateText(prompt: string): Promise<string>;
}
