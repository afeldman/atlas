package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/afeldman/atlas/internal/config"
	"github.com/afeldman/atlas/internal/llm"
	"github.com/afeldman/atlas/internal/orchestrator"
	"github.com/afeldman/atlas/internal/runtime"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run [PROMPT]",
	Short: "Run the Atlas orchestrator on a given task",
	Long: `Run the Atlas orchestrator to solve a task.

The orchestrator will:
1. Generate a plan using the Planner agent
2. Generate multiple solutions using Coder agents in parallel
3. Review the solutions using the Reviewer agent
4. Select the best solution using the Judge agent

Example:
  atlas run "create a REST API in Go"
  atlas run -p mammoth "implement a LRU cache"`,

	Args: cobra.MinimumNArgs(1),
	RunE: runRun,
}

func runRun(cmd *cobra.Command, args []string) error {
	// Get flags
	configPath, _ := cmd.Flags().GetString("config")
	providerName, _ := cmd.Flags().GetString("provider")
	verbose, _ := cmd.Flags().GetBool("verbose")

	// Build prompt from args
	prompt := strings.Join(args, " ")

	// Setup logger
	var logger runtime.Logger
	if verbose {
		logger = runtime.NewVerboseLogger()
	} else {
		logger = runtime.NewLogger()
	}

	logger.Info("Atlas starting", map[string]interface{}{
		"provider": providerName,
		"verbose":  verbose,
	})

	// Load configuration
	if configPath == "" {
		configPath = config.GetConfigPath()
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		logger.Error("Failed to load config", err)
		return fmt.Errorf("load config: %w", err)
	}

	// Get provider configuration
	providerCfg, ok := cfg.GetProvider(providerName)
	if !ok {
		return fmt.Errorf("provider '%s' not configured. Run 'atlas config init' first", providerName)
	}

	// Validate provider configuration
	if providerCfg.APIKey == "" {
		return fmt.Errorf("API key not set for provider '%s'. Set ATLAS_%s_API_KEY environment variable", strings.ToUpper(providerName), strings.ToUpper(providerName))
	}

	if providerCfg.Model == "" {
		return fmt.Errorf("model not configured for provider '%s'", providerName)
	}

	// Create provider
	var provider llm.Provider

	switch providerCfg.Type {
	case "openai":
		provider = llm.NewOpenAIProvider(providerName, providerCfg)
	default:
		return fmt.Errorf("unsupported provider type: %s", providerCfg.Type)
	}

	logger.Info("Provider initialized", map[string]interface{}{
		"provider": provider.Name(),
		"model":    providerCfg.Model,
	})

	// Create orchestrator
	orchestratorCfg := orchestrator.Config{
		PlannerModel:  providerCfg.Model,
		CoderModels:   []string{providerCfg.Model, providerCfg.Model}, // Run 2 coders in parallel
		ReviewerModel: providerCfg.Model,
		JudgeModel:    providerCfg.Model,
		Provider:      provider,
		Logger:        logger,
	}

	orch := orchestrator.New(orchestratorCfg)

	// Run orchestrator
	logger.Info("Running orchestrator", map[string]interface{}{
		"prompt": prompt,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*60) // 5 minute timeout
	defer cancel()

	result, err := orch.Run(ctx, prompt, 0.7)
	if err != nil {
		logger.Error("Orchestration failed", err)
		return err
	}

	// Output result
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println(result)
	fmt.Println(strings.Repeat("=", 80))

	logger.Info("Atlas completed successfully", nil)
	return nil
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.Flags().StringP("output", "o", "", "Output file path (optional)")
	runCmd.Flags().Float32P("temperature", "t", 0.7, "Model temperature (0.0-2.0)")
}
