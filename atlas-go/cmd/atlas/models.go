package main

import (
	"fmt"
	"strings"

	"github.com/afeldman/atlas/internal/config"
	"github.com/spf13/cobra"
)

var modelsCmd = &cobra.Command{
	Use:   "models",
	Short: "List configured models",
	Long:  `Show all configured LLM models and their providers.`,
	RunE:  runModels,
}

func runModels(cmd *cobra.Command, args []string) error {
	configPath := config.GetConfigPath()
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if len(cfg.Providers) == 0 {
		fmt.Println("No providers configured.")
		fmt.Println("Run 'atlas config init' to set up providers.")
		return nil
	}

	fmt.Println("Configured Models")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("%-15s %-20s %-25s\n", "Provider", "Model", "Type")
	fmt.Println(strings.Repeat("-", 60))

	for name, provider := range cfg.Providers {
		fmt.Printf("%-15s %-20s %-25s\n", name, provider.Model, provider.Type)
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Total: %d providers configured\n", len(cfg.Providers))

	return nil
}

func init() {
	rootCmd.AddCommand(modelsCmd)
}
