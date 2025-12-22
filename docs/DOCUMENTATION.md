# Project Documentation

Generated: 2025-12-22T13:14:59.380Z
Total Files Documented: 5

## Overview
This project provides a modular LLM (Large Language Model) management system for various providers such as OpenAI, Ollama, and LM Studio. It is designed to abstract the differences in APIs of these providers and provide a unified interface for interacting with them. The main components of this system are:

1. **Manager**: This module handles the overall LLM management tasks. It provides functionalities to interact with different providers and get information about available models, temperature settings, etc.
2. **Providers**: These modules represent the specific implementations for each LLM provider (OpenAI, Ollama, LM Studio). They contain the logic to make API calls to their respective APIs, handle responses, and provide a consistent interface for interacting with them.
3. **Types**: This module defines the types used across the system, such as `ChatMessage`, `LLMConfig`, `ChatResponse`, and `LLMProvider`.

## Modules

### Manager (manager.ts)
The Manager module is responsible for managing LLMs across different providers. It provides functionality to get information about available models, temperature settings, etc. 

#### Classes
- **LLMManager**: This class manages the interactions with different LLM providers. It allows switching between different providers and getting information about available models and other settings.

### OpenAI Provider (openai.ts)
The OpenAI provider module implements the specific logic for interacting with the OpenAI API. It handles creating prompts, making API calls to generate completions, handling errors, and processing responses.

#### Functions
- **model()**: This function creates a prompt from an array of messages and sends it to the OpenAI API. The `temperature` and `maxTokens` parameters can be customized per call.
- **response()**: This function makes an API call to the OpenAI API to generate completions for a given prompt. It handles errors and returns the response data.

### Ollama Provider (ollama.ts)
The Ollama provider module implements the specific logic for interacting with the Ollama API. Similar to the OpenAI provider, it creates prompts, makes API calls to generate completions, handles errors, and processes responses.

#### Functions
- **model()**: This function creates a prompt from an array of messages and sends it to the Ollama API. The `temperature` parameter can be customized per call.
- **response()**: This function makes an API call to the Ollama API to generate completions for a given prompt. It handles errors and returns the response data.

### LM Studio Provider (lmstudio.ts)
The LM Studio provider module implements the specific logic for interacting with the LM Studio API. Like the OpenAI and Ollama providers, it creates prompts, makes API calls to generate completions, handles errors, and processes responses.

#### Functions
- **model()**: This function creates a prompt from an array of messages and sends it to the LM Studio API. The `temperature` and `maxTokens` parameters can be customized per call.
- **response()**: This function makes an API call to the LM Studio API to generate completions for a given prompt. It handles errors and returns the response data.

## Usage Examples
Here's an example of how you might use this system in your code:

```typescript
import { LLMManager } from './manager';

const llmManager = new LLMManager();
llmManager.use('openai');  // Switch to OpenAI provider

// Get information about available models
console.log(llmManager.available());

// Generate completion for a prompt
const response = await llmManager.chat([{ role: 'user', content: 'Hello, how are you?' }]);
console.log(response);
```
In this example, we first create an `LLMManager` instance and switch to the OpenAI provider. We then get information about available models and generate a completion for a prompt. The completion is printed out to the console.

## Types (types.ts)
The Types module defines types used across the system. These include `ChatMessage`, which represents a message in the chat, `LLMConfig`, which contains configuration options for LLMs, and `ChatResponse`, which represents a response from an LLM.

## Conclusion
This project provides a flexible and unified interface for interacting with different LLM providers. It allows you to switch between providers easily and handle various configurations for each provider. The system is designed to be extensible, so it can easily support more providers in the future.
