package main

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "atlas",
	Short: "Atlas - Multi-agent AI orchestration CLI",
	Long: `Atlas is a production-grade AI agent orchestration system.

It coordinates multiple AI agents to plan, code, review, and evaluate solutions
to your tasks. Supports multiple LLM providers and local models.`,
	Version: "0.1.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file path (default: ~/.config/atlas/config.yaml)")
	rootCmd.PersistentFlags().StringP("provider", "p", "openai", "LLM provider to use")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose output")
}
