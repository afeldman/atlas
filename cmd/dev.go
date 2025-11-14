package cmd

import (
    "fmt"

    "github.com/spf13/cobra"
)

// dev (alias: code) – future full developer agent:
// - can plan multi-step changes
// - run git commands (via exec)
// - run go test/build
// - create/update READMEs and project structure
// For now it's a placeholder so the UX is already wired.
var devCmd = &cobra.Command{
    Use:   "dev",
    Short: "Developer agent (planned) – code, structure, git, tests",
    RunE: func(cmd *cobra.Command, args []string) error {
        fmt.Println("dev/code command is not implemented yet. Planned: full developer agent (git, tests, project structure).")
        return nil
    },
}

var codeCmd = &cobra.Command{
    Use:   "code",
    Short: "Alias for dev (developer agent, planned)",
    RunE: func(cmd *cobra.Command, args []string) error {
        return devCmd.RunE(cmd, args)
    },
}

func init() {
    rootCmd.AddCommand(devCmd)
    rootCmd.AddCommand(codeCmd)
}
