package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/afeldman/atlas/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage Atlas configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize Atlas configuration",
	Long: `Initialize Atlas configuration interactively.

This will guide you through setting up LLM providers.`,
	RunE: runConfigInit,
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	configPath := config.GetConfigPath()

	fmt.Println("Atlas Configuration Setup")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("Config file: %s\n\n", configPath)

	// Start with empty config
	cfg := &config.Config{}

	reader := bufio.NewReader(os.Stdin)

	// Setup default provider
	fmt.Println("Setting up OpenAI-compatible provider")
	fmt.Print("Provider name (default: openai): ")
	providerName, _ := reader.ReadString('\n')
	providerName = strings.TrimSpace(providerName)
	if providerName == "" {
		providerName = "openai"
	}

	fmt.Print("Base URL (default: https://api.openai.com/v1): ")
	baseURL, _ := reader.ReadString('\n')
	baseURL = strings.TrimSpace(baseURL)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	fmt.Print("Model (e.g. gpt-4, gpt-4o): ")
	model, _ := reader.ReadString('\n')
	model = strings.TrimSpace(model)
	if model == "" {
		model = "gpt-4o"
	}

	fmt.Print("API Key (or press Enter to use env var): ")
	apiKey, _ := reader.ReadString('\n')
	apiKey = strings.TrimSpace(apiKey)

	if apiKey == "" {
		fmt.Printf("Make sure to set ATLAS_%s_API_KEY environment variable\n", strings.ToUpper(providerName))
	}

	// Add provider to config
	cfg.AddProvider(providerName, "openai", apiKey, baseURL, model)

	// Offer to add another provider
	for {
		fmt.Print("\nAdd another provider? (y/n): ")
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			break
		}

		fmt.Print("Provider name: ")
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		fmt.Print("Base URL: ")
		url, _ := reader.ReadString('\n')
		url = strings.TrimSpace(url)

		fmt.Print("Model: ")
		m, _ := reader.ReadString('\n')
		m = strings.TrimSpace(m)

		fmt.Print("API Key (or press Enter to use env var): ")
		key, _ := reader.ReadString('\n')
		key = strings.TrimSpace(key)

		cfg.AddProvider(name, "openai", key, url, m)
		fmt.Println("Provider added!")
	}

	// Save configuration
	if err := cfg.Save(configPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("\n✓ Configuration saved to %s\n", configPath)
	fmt.Println("\nYou can now run: atlas run \"your task here\"")

	return nil
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runConfigShow,
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	configPath := config.GetConfigPath()
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Println("Current Configuration")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("Config file: %s\n\n", configPath)

	if len(cfg.Providers) == 0 {
		fmt.Println("No providers configured. Run 'atlas config init'")
		return nil
	}

	for name, provider := range cfg.Providers {
		fmt.Printf("Provider: %s\n", name)
		fmt.Printf("  Type:     %s\n", provider.Type)
		fmt.Printf("  Base URL: %s\n", provider.BaseURL)
		fmt.Printf("  Model:    %s\n", provider.Model)
		fmt.Printf("  API Key:  %s\n", maskAPIKey(provider.APIKey))
		fmt.Println()
	}

	return nil
}

func maskAPIKey(key string) string {
	if key == "" {
		return "(from environment)"
	}
	if len(key) <= 4 {
		return "****"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
}
