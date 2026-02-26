package config

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents the entire Atlas configuration
type Config struct {
	Providers map[string]ProviderConfig `mapstructure:"providers"`
	Agents    map[string]AgentConfig    `mapstructure:"agents"`
	Tools     ToolsConfig               `mapstructure:"tools"`
	Logging   LoggingConfig             `mapstructure:"logging"`
}

// ProviderConfig represents a single LLM provider configuration
type ProviderConfig struct {
	Type    string            `mapstructure:"type"`
	BaseURL string            `mapstructure:"base_url"`
	APIKey  string            `mapstructure:"api_key"`
	Model   string            `mapstructure:"model"`
	Extra   map[string]string `mapstructure:"extra"`
}

// AgentConfig represents an agent configuration
type AgentConfig struct {
	Provider   string   `mapstructure:"provider"`
	Model      string   `mapstructure:"model"`
	SystemMsg  string   `mapstructure:"system_message"`
	MaxRetries int      `mapstructure:"max_retries"`
	Timeout    int      `mapstructure:"timeout_seconds"`
	Tools      []string `mapstructure:"tools"`
}

// ToolsConfig represents tool configurations
type ToolsConfig struct {
	Filesystem FilesystemToolConfig `mapstructure:"filesystem"`
	Terminal   TerminalToolConfig   `mapstructure:"terminal"`
	Git        GitToolConfig        `mapstructure:"git"`
}

// FilesystemToolConfig allows or disallows filesystem access
type FilesystemToolConfig struct {
	Enabled      bool     `mapstructure:"enabled"`
	AllowedPaths []string `mapstructure:"allowed_paths"`
}

// TerminalToolConfig controls terminal access
type TerminalToolConfig struct {
	Enabled     bool     `mapstructure:"enabled"`
	AllowedCmds []string `mapstructure:"allowed_commands"`
	MaxExecTime int      `mapstructure:"max_exec_time_seconds"`
	SavedirSize int      `mapstructure:"output_save_dir_size_mb"`
}

// GitToolConfig controls git operations
type GitToolConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"` // json or text
}

// LoadConfig loads configuration from YAML file or environment
func LoadConfig(configPath string) (*Config, error) {
	// Set default values
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "text")
	viper.SetDefault("tools.filesystem.enabled", false)
	viper.SetDefault("tools.terminal.enabled", false)
	viper.SetDefault("tools.terminal.max_exec_time_seconds", 300)

	// Setup environment variable binding
	viper.SetEnvPrefix("ATLAS")
	viper.AutomaticEnv()

	if configPath == "" {
		// Try to find default config locations
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}

		// Check multiple default locations
		defaultPaths := []string{
			filepath.Join(homeDir, ".atlas", "config.yaml"),
			filepath.Join(homeDir, ".config", "atlas", "config.yaml"),
			"./config.yaml",
		}

		for _, path := range defaultPaths {
			if _, err := os.Stat(path); err == nil {
				configPath = path
				break
			}
		}
	}

	if configPath != "" {
		viper.SetConfigFile(configPath)
		if err := viper.ReadInConfig(); err != nil {
			slog.Warn("failed to read config", "path", configPath, "error", err)
		}
	}

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Initialize empty maps if needed
	if cfg.Providers == nil {
		cfg.Providers = make(map[string]ProviderConfig)
	}
	if cfg.Agents == nil {
		cfg.Agents = make(map[string]AgentConfig)
	}

	return cfg, nil
}

// SaveConfig saves configuration to a YAML file
func SaveConfig(cfg *Config, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// For this minimal implementation, we'll write YAML manually
	// In production, you'd use a proper YAML serializer
	yamlContent := generateYAML(cfg)
	if err := os.WriteFile(path, []byte(yamlContent), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func generateYAML(cfg *Config) string {
	yaml := "# Atlas Configuration\n\n"

	yaml += "providers:\n"
	for name, prov := range cfg.Providers {
		yaml += fmt.Sprintf("  %s:\n", name)
		yaml += fmt.Sprintf("    type: %s\n", prov.Type)
		yaml += fmt.Sprintf("    base_url: %s\n", prov.BaseURL)
		yaml += fmt.Sprintf("    api_key: ${%s}\n", prov.APIKey)
		yaml += fmt.Sprintf("    model: %s\n\n", prov.Model)
	}

	yaml += "agents:\n"
	for name, agent := range cfg.Agents {
		yaml += fmt.Sprintf("  %s:\n", name)
		yaml += fmt.Sprintf("    provider: %s\n", agent.Provider)
		yaml += fmt.Sprintf("    model: %s\n", agent.Model)
		yaml += fmt.Sprintf("    timeout_seconds: %d\n\n", agent.Timeout)
	}

	yaml += "tools:\n"
	yaml += fmt.Sprintf("  filesystem:\n    enabled: %v\n", cfg.Tools.Filesystem.Enabled)
	yaml += fmt.Sprintf("  terminal:\n    enabled: %v\n", cfg.Tools.Terminal.Enabled)
	yaml += fmt.Sprintf("  git:\n    enabled: %v\n", cfg.Tools.Git.Enabled)

	yaml += "\nlogging:\n"
	yaml += fmt.Sprintf("  level: %s\n", cfg.Logging.Level)
	yaml += fmt.Sprintf("  format: %s\n", cfg.Logging.Format)

	return yaml
}

// GetProvider returns a provider config by name
func (c *Config) GetProvider(name string) (ProviderConfig, error) {
	prov, ok := c.Providers[name]
	if !ok {
		return ProviderConfig{}, fmt.Errorf("provider %s not found", name)
	}
	return prov, nil
}

// ValidateConfig checks if the configuration is valid
func (c *Config) ValidateConfig() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("no providers configured")
	}

	for name, prov := range c.Providers {
		if prov.Type == "" {
			return fmt.Errorf("provider %s missing type", name)
		}
		if prov.Model == "" {
			return fmt.Errorf("provider %s missing model", name)
		}
	}

	if len(c.Agents) == 0 {
		return fmt.Errorf("no agents configured")
	}

	return nil
}
