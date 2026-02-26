package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/afeldman/atlas/internal/agents"
	"github.com/afeldman/atlas/internal/config"
	"github.com/afeldman/atlas/internal/mcp"
	"github.com/afeldman/atlas/internal/orchestrator"
	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "atlas",
	Short: "Atlas - Multi-Agent AI Assistant",
	Long: `Atlas is a CLI-first AI assistant with multi-agent orchestration.
Supports multiple LLM providers through MCP (Model Context Protocol).`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		setupLogging()
	},
}

var runCmd = &cobra.Command{
	Use:   "run [prompt]",
	Short: "Run the orchestrator with a prompt",
	Long:  "Run the multi-agent orchestrator to solve a task or generate code",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runOrchestrator(args[0])
	},
}

var modelsCmd = &cobra.Command{
	Use:   "models",
	Short: "List available models",
	Long:  "Show configured MCP servers and models",
	RunE: func(cmd *cobra.Command, args []string) error {
		return listModels()
	},
}

var configInitCmd = &cobra.Command{
	Use:   "config init",
	Short: "Initialize configuration",
	Long:  "Create a new Atlas configuration file",
	RunE: func(cmd *cobra.Command, args []string) error {
		return initConfig()
	},
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Run diagnostics",
	Long:  "Check system configuration and MCP connectivity",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDoctor()
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ~/.atlas/config.yaml)")

	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(modelsCmd)
	rootCmd.AddCommand(configInitCmd)
	rootCmd.AddCommand(doctorCmd)

	// Initialize agent management commands
	initAgentCommands()
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		slog.Error("execution failed", "error", err)
		os.Exit(1)
	}
}

// setupLogging initializes structured logging
func setupLogging() {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	handler := slog.NewTextHandler(os.Stdout, opts)
	slog.SetDefault(slog.New(handler))
}

// runOrchestrator executes the multi-agent orchestrator
func runOrchestrator(prompt string) error {
	ctx := context.Background()

	// Load config
	cfg, err := config.LoadConfig(cfgFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := cfg.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Create MCP client (using first configured provider)
	var mcpClient *mcp.MCPClient
	for _, provCfg := range cfg.Providers {
		mcpClient = mcp.NewMCPClient(provCfg.BaseURL)
		slog.Info("using mcp provider", "url", provCfg.BaseURL)
		break
	}

	if mcpClient == nil {
		return fmt.Errorf("no MCP provider configured")
	}

	// Get model from first provider or default
	var model string
	for _, prov := range cfg.Providers {
		model = prov.Model
		break
	}
	if model == "" {
		model = "gpt-4"
	}

	// Create standard agents: PO -> Developer -> Customer
	poAgent := agents.NewPOAgent(mcpClient, model)
	devAgent := agents.NewDeveloperAgent(mcpClient, model)
	custAgent := agents.NewCustomerAgent(mcpClient, model)

	// Create and run orchestrator
	orch := orchestrator.NewOrchestrator(
		poAgent,
		devAgent,
		custAgent,
	)

	slog.Info("starting orchestrator", "request", prompt)
	result, err := orch.Run(ctx, orchestrator.Request{
		UserRequest: prompt,
		Context:     "",
	})
	if err != nil {
		return fmt.Errorf("orchestration failed: %w", err)
	}

	// Output results
	fmt.Println("\n=== ATLAS ORCHESTRATOR RESULTS ===\n")
	fmt.Println("PRODUCT OWNER ANALYSIS:")
	fmt.Println(result.POOutput)
	fmt.Println("\n=== DEVELOPER IMPLEMENTATION ===")
	fmt.Println(result.DeveloperCode)
	if result.CustomerReview != "" {
		fmt.Println("\n=== CUSTOMER REVIEW ===")
		fmt.Println(result.CustomerReview)
	}
	fmt.Printf("\nWorkflow completed successfully: %v\n", result.Success)

	return nil
}

// listModels lists all configured MCP providers
func listModels() error {
	cfg, err := config.LoadConfig(cfgFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Println("Configured MCP Providers:")
	fmt.Println("=========================")

	if len(cfg.Providers) == 0 {
		fmt.Println("No providers configured.")
		return nil
	}

	for name, prov := range cfg.Providers {
		fmt.Printf("\n%s:\n", name)
		fmt.Printf("  Type:  %s\n", prov.Type)
		fmt.Printf("  Model: %s\n", prov.Model)
		fmt.Printf("  URL:   %s\n", prov.BaseURL)
	}

	return nil
}

// initConfig creates a default configuration
func initConfig() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := fmt.Sprintf("%s/.atlas", homeDir)
	configPath := fmt.Sprintf("%s/config.yaml", configDir)

	// Check if already exists
	if _, err := os.Stat(configPath); err == nil {
		fmt.Printf("Config already exists at %s\n", configPath)
		return nil
	}

	// Create default config
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"openai": {
				Type:    "mcp",
				BaseURL: "http://localhost:3000", // MCP server URL
				APIKey:  "${OPENAI_API_KEY}",
				Model:   "gpt-4",
			},
		},
		Agents: map[string]config.AgentConfig{
			"planner": {
				Provider:   "openai",
				Model:      "gpt-4",
				Timeout:    60,
				MaxRetries: 2,
			},
			"coder": {
				Provider:   "openai",
				Model:      "gpt-4",
				Timeout:    120,
				MaxRetries: 2,
			},
		},
		Tools: config.ToolsConfig{
			Filesystem: config.FilesystemToolConfig{Enabled: false},
			Terminal:   config.TerminalToolConfig{Enabled: false},
			Git:        config.GitToolConfig{Enabled: false},
		},
		Logging: config.LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}

	if err := config.SaveConfig(cfg, configPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("Config created at %s\n", configPath)
	fmt.Printf("Please configure your MCP server endpoint in the config file.\n")
	fmt.Printf("MCP servers support: OpenAI, Anthropic, Ollama, LMStudio, and more.\n")

	return nil
}

// runDoctor runs system diagnostics
func runDoctor() error {
	fmt.Println("Atlas Diagnostics")
	fmt.Println("=================\n")

	// Check config
	fmt.Print("Checking configuration... ")
	cfg, err := config.LoadConfig(cfgFile)
	if err != nil {
		fmt.Println("FAIL:", err)
	} else {
		fmt.Println("OK")
		fmt.Printf("  Providers configured: %d\n", len(cfg.Providers))
		fmt.Printf("  Agents configured: %d\n", len(cfg.Agents))
	}

	// Check environment
	fmt.Print("Checking MCP connectivity... ")
	if len(cfg.Providers) > 0 {
		for name, prov := range cfg.Providers {
			fmt.Printf("\n  %s: %s", name, prov.BaseURL)
			// Could add actual connectivity check here
		}
		fmt.Println()
	} else {
		fmt.Println("WARNING - No MCP providers configured")
	}

	fmt.Println("\nDoctor check complete.")
	return nil
}
