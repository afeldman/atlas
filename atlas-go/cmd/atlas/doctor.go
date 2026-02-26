package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/afeldman/atlas/internal/config"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose Atlas setup",
	Long: `Run diagnostic checks to verify Atlas setup.

Checks:
- Configuration file exists
- Providers are configured
- Environment variables are set
- Model selection`,
	RunE: runDoctor,
}

func runDoctor(cmd *cobra.Command, args []string) error {
	fmt.Println("Atlas Doctor - Diagnostic Report")
	fmt.Println(strings.Repeat("=", 60))

	// Check 1: Configuration file
	configPath := config.GetConfigPath()
	fmt.Print("\n✓ Checking configuration file... ")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Printf("NOT FOUND\n")
		fmt.Printf("  Path: %s\n", configPath)
		fmt.Printf("  Run 'atlas config init' to set up configuration\n")
	} else {
		fmt.Printf("OK\n")
		fmt.Printf("  Path: %s\n", configPath)
	}

	// Check 2: Load configuration
	fmt.Print("✓ Checking configuration validity... ")
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Printf("ERROR\n")
		fmt.Printf("  %v\n", err)
		return nil
	}
	fmt.Printf("OK\n")

	// Check 3: Providers configured
	fmt.Print("✓ Checking providers... ")
	if len(cfg.Providers) == 0 {
		fmt.Printf("NONE CONFIGURED\n")
		fmt.Printf("  Run 'atlas config init' to add providers\n")
	} else {
		fmt.Printf("OK\n")
		fmt.Printf("  Providers configured: %d\n", len(cfg.Providers))
		for name, provider := range cfg.Providers {
			apiKeyOK := provider.APIKey != ""
			if !apiKeyOK {
				apiKeyOK = os.Getenv(fmt.Sprintf("ATLAS_%s_API_KEY", strings.ToUpper(name))) != ""
			}

			status := "✓"
			if !apiKeyOK {
				status = "✗"
			}

			fmt.Printf("    %s %s (%s) - model: %s - API Key: %s\n",
				status, name, provider.Type, provider.Model,
				boolToStatus(apiKeyOK))
		}
	}

	// Check 4: Environment variables
	fmt.Print("\n✓ Checking environment variables... ")
	hasEnv := false
	for name := range cfg.Providers {
		envKey := fmt.Sprintf("ATLAS_%s_API_KEY", strings.ToUpper(name))
		if os.Getenv(envKey) != "" {
			hasEnv = true
			fmt.Printf("\n    Found: %s (masked)\n", envKey)
		}
	}
	if !hasEnv {
		fmt.Printf("NONE SET\n")
		fmt.Printf("  You can set API keys via environment variables:\n")
		fmt.Printf("  export ATLAS_OPENAI_API_KEY=your_key_here\n")
	} else {
		fmt.Printf("\n")
	}

	// Summary
	fmt.Println("\n" + strings.Repeat("=", 60))
	if len(cfg.Providers) > 0 {
		defaultProvider := ""
		for name := range cfg.Providers {
			defaultProvider = name
			break
		}

		apiKeyOK := cfg.Providers[defaultProvider].APIKey != ""
		if !apiKeyOK {
			apiKeyOK = os.Getenv(fmt.Sprintf("ATLAS_%s_API_KEY", strings.ToUpper(defaultProvider))) != ""
		}

		if apiKeyOK {
			fmt.Printf("✓ Atlas is ready to use!\n")
			fmt.Printf("\nQuick start:\n")
			fmt.Printf("  atlas run \"create a REST API in Go\"\n")
		} else {
			fmt.Printf("✗ API key not configured\n")
			fmt.Printf("\nTo fix:\n")
			fmt.Printf("  Set ATLAS_%s_API_KEY environment variable\n", strings.ToUpper(defaultProvider))
		}
	} else {
		fmt.Printf("✗ No providers configured\n")
		fmt.Printf("\nTo fix:\n")
		fmt.Printf("  Run 'atlas config init'\n")
	}

	return nil
}

func boolToStatus(b bool) string {
	if b {
		return "OK"
	}
	return "NOT SET"
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
