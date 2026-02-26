package main

import (
	"fmt"

	"github.com/afeldman/atlas/internal/manager"
	"github.com/spf13/cobra"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Manage agent.md documentation",
	Long: `Manage agent.md documentation for tracking agents, workflows, and learnings.
Similar to Ralph's AGENTS.md, this tracks work steps and insights.`,
}

var initAgentCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize agent.md with Atlas defaults",
	Long:  "Create or reinitialize agent.md with default Atlas agents and configuration",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]
		filepath := "agent.md"

		// Create manager
		mgr := manager.NewAgentDocManager(filepath)

		// Load or create new doc
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("failed to load agent.md: %w", err)
		}

		// Create new document with project name
		mgr.NewDocument(projectName)

		// Initialize with Atlas defaults
		if err := mgr.InitializeWithAtlasDefaults(); err != nil {
			return fmt.Errorf("failed to initialize with defaults: %w", err)
		}

		// Save to file
		if err := mgr.Save(); err != nil {
			return fmt.Errorf("failed to save agent.md: %w", err)
		}

		fmt.Printf("✅ Initialized agent.md for project: %s\n", projectName)
		fmt.Printf("📄 File: %s\n", filepath)
		fmt.Printf("\n%s\n", mgr.Summary())

		return nil
	},
}

var showAgentCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current agent.md content",
	Long:  "Show the current agent.md documentation",
	RunE: func(cmd *cobra.Command, args []string) error {
		filepath := "agent.md"

		// Create manager and load
		mgr := manager.NewAgentDocManager(filepath)
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("failed to load agent.md: %w", err)
		}

		// Display markdown
		markdown := mgr.GetMarkdown()
		fmt.Println(markdown)

		return nil
	},
}

var summaryAgentCmd = &cobra.Command{
	Use:   "summary",
	Short: "Show agent.md summary",
	Long:  "Display a summary of the current agent.md status",
	RunE: func(cmd *cobra.Command, args []string) error {
		filepath := "agent.md"

		// Create manager and load
		mgr := manager.NewAgentDocManager(filepath)
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("failed to load agent.md: %w", err)
		}

		// Display summary
		fmt.Println(mgr.Summary())

		return nil
	},
}

var listAgentsCmd = &cobra.Command{
	Use:   "list-agents",
	Short: "List all configured agents",
	Long:  "Show list of agents with their roles and settings",
	RunE: func(cmd *cobra.Command, args []string) error {
		filepath := "agent.md"

		// Create manager and load
		mgr := manager.NewAgentDocManager(filepath)
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("failed to load agent.md: %w", err)
		}

		doc := mgr.GetDoc()
		if len(doc.Agents) == 0 {
			fmt.Println("No agents configured. Run 'atlas agent init <project-name>' to initialize.")
			return nil
		}

		fmt.Println("\n📋 Configured Agents:")
		fmt.Println("═══════════════════════════════════════════════════════════")

		for i, agent := range doc.Agents {
			fmt.Printf("\n%d. %s\n", i+1, agent.Name)
			fmt.Printf("   Role: %s\n", agent.Role)
			fmt.Printf("   Temperature: %.1f | Max Tokens: %d\n", agent.Temperature, agent.MaxTokens)
			fmt.Printf("   Responsibility: %s\n", agent.Responsibility)
		}

		fmt.Println("\n")
		return nil
	},
}

var listLearningsCmd = &cobra.Command{
	Use:   "learnings",
	Short: "Show learnings from previous iterations",
	Long:  "Display patterns and insights discovered during previous agent runs",
	RunE: func(cmd *cobra.Command, args []string) error {
		filepath := "agent.md"

		// Create manager and load
		mgr := manager.NewAgentDocManager(filepath)
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("failed to load agent.md: %w", err)
		}

		doc := mgr.GetDoc()
		if len(doc.Learnings) == 0 {
			fmt.Println("No learnings recorded yet. Run agents to discover patterns.")
			return nil
		}

		fmt.Println("\n📚 Learnings from Previous Iterations:")
		fmt.Println("═══════════════════════════════════════════════════════════")

		for _, learning := range doc.Learnings {
			fmt.Printf("\n• %s (%s) - %s\n", learning.Pattern, learning.Agent, learning.Date.Format("2006-01-02"))
			fmt.Printf("  Description: %s\n", learning.Description)
			fmt.Printf("  Impact: %s\n", learning.Impact)
		}

		fmt.Println("\n")
		return nil
	},
}

var gotchasCmd = &cobra.Command{
	Use:   "gotchas",
	Short: "Show common gotchas and pitfalls",
	Long:  "Display discovered gotchas that should be avoided",
	RunE: func(cmd *cobra.Command, args []string) error {
		filepath := "agent.md"

		// Create manager and load
		mgr := manager.NewAgentDocManager(filepath)
		if err := mgr.Load(); err != nil {
			return fmt.Errorf("failed to load agent.md: %w", err)
		}

		doc := mgr.GetDoc()
		if len(doc.CommonGotchas) == 0 {
			fmt.Println("No gotchas recorded yet.")
			return nil
		}

		fmt.Println("\n⚠️  Common Gotchas:")
		fmt.Println("═══════════════════════════════════════════════════════════")
		for _, gotcha := range doc.CommonGotchas {
			fmt.Printf("• %s\n", gotcha)
		}

		fmt.Println("\n")
		return nil
	},
}

func initAgentCommands() {
	rootCmd.AddCommand(agentCmd)

	agentCmd.AddCommand(initAgentCmd)
	agentCmd.AddCommand(showAgentCmd)
	agentCmd.AddCommand(summaryAgentCmd)
	agentCmd.AddCommand(listAgentsCmd)
	agentCmd.AddCommand(listLearningsCmd)
	agentCmd.AddCommand(gotchasCmd)
}
