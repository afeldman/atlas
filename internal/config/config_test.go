package config

import (
	"os"
	"testing"
)

func TestConfigCreation(t *testing.T) {
	cfg := &Config{
		Providers: make(map[string]ProviderConfig),
		Agents:    make(map[string]AgentConfig),
	}

	if cfg.Providers == nil {
		t.Error("Expected providers map to be initialized")
	}

	if cfg.Agents == nil {
		t.Error("Expected agents map to be initialized")
	}
}

func TestProviderConfig(t *testing.T) {
	provider := ProviderConfig{
		Type:    "mcp",
		BaseURL: "http://localhost:3000",
		APIKey:  "test-key",
		Model:   "gpt-4",
	}

	if provider.Type != "mcp" {
		t.Errorf("Expected type 'mcp', got '%s'", provider.Type)
	}

	if provider.BaseURL != "http://localhost:3000" {
		t.Errorf("Expected base URL 'http://localhost:3000', got '%s'", provider.BaseURL)
	}
}

func TestAgentConfig(t *testing.T) {
	agent := AgentConfig{
		Provider:   "openai",
		Model:      "gpt-4",
		MaxRetries: 3,
		Timeout:    60,
	}

	if agent.Provider != "openai" {
		t.Errorf("Expected provider 'openai', got '%s'", agent.Provider)
	}

	if agent.MaxRetries != 3 {
		t.Errorf("Expected max retries 3, got %d", agent.MaxRetries)
	}
}

func TestToolsConfig(t *testing.T) {
	tools := ToolsConfig{
		Filesystem: FilesystemToolConfig{
			Enabled:      true,
			AllowedPaths: []string{"/tmp"},
		},
		Terminal: TerminalToolConfig{
			Enabled: false,
		},
		Git: GitToolConfig{
			Enabled: true,
		},
	}

	if !tools.Filesystem.Enabled {
		t.Error("Expected filesystem tool to be enabled")
	}

	if tools.Terminal.Enabled {
		t.Error("Expected terminal tool to be disabled")
	}

	if len(tools.Filesystem.AllowedPaths) != 1 {
		t.Errorf("Expected 1 allowed path, got %d", len(tools.Filesystem.AllowedPaths))
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	tmpFile := "/tmp/test-config.yaml"
	defer os.Remove(tmpFile)

	// Create test config
	cfg := &Config{
		Providers: map[string]ProviderConfig{
			"test": {
				Type:    "mcp",
				BaseURL: "http://localhost:3000",
				Model:   "test-model",
			},
		},
		Agents: map[string]AgentConfig{
			"test-agent": {
				Provider:   "test",
				Model:      "test-model",
				MaxRetries: 2,
				Timeout:    30,
			},
		},
		Tools: ToolsConfig{
			Filesystem: FilesystemToolConfig{
				Enabled: true,
			},
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}

	// Save config
	err := SaveConfig(cfg, tmpFile)
	if err != nil {
		t.Errorf("Failed to save config: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Error("Config file was not created")
	}

	// Load config
	loadedCfg, err := LoadConfig(tmpFile)
	if err != nil {
		t.Errorf("Failed to load config: %v", err)
	}

	// Verify loaded config
	if len(loadedCfg.Providers) != 1 {
		t.Errorf("Expected 1 provider, got %d", len(loadedCfg.Providers))
	}

	if loadedCfg.Providers["test"].Model != "test-model" {
		t.Errorf("Expected model 'test-model', got '%s'", loadedCfg.Providers["test"].Model)
	}

	if loadedCfg.Logging.Level != "info" {
		t.Errorf("Expected log level 'info', got '%s'", loadedCfg.Logging.Level)
	}
}

func TestValidateConfig(t *testing.T) {
	// Valid config
	validCfg := &Config{
		Providers: map[string]ProviderConfig{
			"test": {
				Type:    "mcp",
				BaseURL: "http://localhost:3000",
				Model:   "test-model",
			},
		},
		Agents: map[string]AgentConfig{
			"test-agent": {
				Provider: "test",
				Model:    "test-model",
			},
		},
		Logging: LoggingConfig{
			Level: "info",
		},
	}

	err := validCfg.ValidateConfig()
	if err != nil {
		t.Errorf("Valid config should not return error: %v", err)
	}

	// Invalid config - no providers
	invalidCfg := &Config{
		Providers: make(map[string]ProviderConfig),
	}

	err = invalidCfg.ValidateConfig()
	if err == nil {
		t.Error("Expected error for config with no providers")
	}
}

func TestLoggingConfig(t *testing.T) {
	logging := LoggingConfig{
		Level:  "debug",
		Format: "json",
	}

	if logging.Level != "debug" {
		t.Errorf("Expected level 'debug', got '%s'", logging.Level)
	}

	if logging.Format != "json" {
		t.Errorf("Expected format 'json', got '%s'", logging.Format)
	}
}

func TestConfigWithEnvironmentVariables(t *testing.T) {
	// Set environment variable
	os.Setenv("TEST_API_KEY", "secret-key-123")
	defer os.Unsetenv("TEST_API_KEY")

	cfg := &Config{
		Providers: map[string]ProviderConfig{
			"test": {
				Type:    "mcp",
				BaseURL: "http://localhost:3000",
				APIKey:  "${TEST_API_KEY}",
				Model:   "test-model",
			},
		},
	}

	// In production, config would expand env vars
	// This test just verifies the structure
	if cfg.Providers["test"].APIKey != "${TEST_API_KEY}" {
		t.Errorf("Expected API key placeholder, got '%s'", cfg.Providers["test"].APIKey)
	}
}

func TestMultipleProviders(t *testing.T) {
	cfg := &Config{
		Providers: map[string]ProviderConfig{
			"openai": {
				Type:    "mcp",
				BaseURL: "http://localhost:3000",
				Model:   "gpt-4",
			},
			"anthropic": {
				Type:    "mcp",
				BaseURL: "http://localhost:3001",
				Model:   "claude-3",
			},
			"local": {
				Type:    "mcp",
				BaseURL: "http://localhost:8080",
				Model:   "llama-2",
			},
		},
	}

	if len(cfg.Providers) != 3 {
		t.Errorf("Expected 3 providers, got %d", len(cfg.Providers))
	}

	// Verify each provider
	if _, exists := cfg.Providers["openai"]; !exists {
		t.Error("Expected openai provider to exist")
	}

	if cfg.Providers["anthropic"].Model != "claude-3" {
		t.Error("Expected claude-3 model for anthropic provider")
	}
}
