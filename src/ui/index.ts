/**
 * Atlas CLI UI Components
 * ASCII art, colors, and terminal formatting
 */

import { 
  bold, 
  cyan, 
  green, 
  yellow, 
  gray,
  bgBlue,
  bgGreen,
  white
} from "https://deno.land/std@0.208.0/fmt/colors.ts";

export function showWelcome(): void {
  const ascii = `
┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
┃                                                  ┃
┃           ${bold(cyan("🧠  ATLAS CLI v2.0"))}                    ┃
┃                                                  ┃
┃     ${green("Multi-LLM Agent & Second Brain")}           ┃
┃                                                  ┃
┃  ${gray("Powered by LMStudio • Ollama • Gemini")}     ┃
┃                                                  ┃
┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛`;
  
  console.log(ascii);
  console.log();
}

export function showMenu(): void {
  console.log(bold(cyan("Available Commands:")));
  console.log();
  console.log(`  ${green("ask")}              ${gray("Single prompt to any LLM")}`);
  console.log(`  ${green("agent")}           ${gray("Multi-step reasoning with task decomposition")}`);
  console.log(`  ${green("second_brain")}    ${gray("Query Obsidian vault + LLM")}`);
  console.log(`  ${green("plan")}            ${gray("Break down tasks into action items")}`);
  console.log(`  ${green("config")}          ${gray("Manage Atlas configuration")}`);
  console.log();
}

export function showProviders(available: string[], current: string): void {
  console.log(bold(cyan("Available Providers:")));
  console.log();
  for (const provider of available) {
    const symbol = provider === current ? green("✓") : " ";
    console.log(`  ${symbol} ${provider}`);
  }
  console.log();
}

export function showLoading(message: string): (() => void) | null {
  const frames = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];
  let currentFrame = 0;
  
  const interval = setInterval(() => {
    Deno.stdout.writeSync(
      new TextEncoder().encode(`\r${yellow(frames[currentFrame])} ${message}`)
    );
    currentFrame = (currentFrame + 1) % frames.length;
  }, 80);
  
  return () => {
    clearInterval(interval);
    Deno.stdout.writeSync(new TextEncoder().encode("\r"));
  };
}

export function showSuccess(message: string): void {
  console.log(`${green("✓")} ${message}`);
}

export function showError(message: string): void {
  console.error(`${bold(yellow("✗"))} ${message}`);
}

export function showInfo(message: string): void {
  console.log(`${cyan("ℹ")} ${message}`);
}

export function formatCode(code: string, language = "typescript"): string {
  return `\`\`\`${language}\n${code}\n\`\`\``;
}

export function showResponse(response: string, model: string, duration?: number): void {
  console.log();
  console.log(bold(cyan(`Response (${model}):`)));
  console.log(gray("─".repeat(50)));
  console.log(response);
  console.log(gray("─".repeat(50)));
  if (duration) {
    console.log(gray(`⏱  ${(duration / 1000).toFixed(2)}s`));
  }
  console.log();
}
