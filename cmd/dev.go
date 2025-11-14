package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// runGoose startet das externe goose-Binary im aktuellen Projektverzeichnis.
func runGoose(args []string) error {
	bin := viper.GetString("goose_binary")
	if bin == "" {
		bin = "goose"
	}

	cmd := exec.Command(bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	// für Debug-Zwecke kann man später noch ein log einbauen
	return cmd.Run()
}

var devCmd = &cobra.Command{
	Use:   "dev [args...]",
	Short: "Developer agent (wrapper around goose)",
	Long: `Developer agent that wraps the external "goose" CLI.

By default this just runs "goose" in the current project directory.
Any extra arguments are forwarded to the goose binary.`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Optional: kleine Info ausgeben
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "mcli dev → starting goose (no extra args)...")
		} else {
			fmt.Fprintf(os.Stderr, "mcli dev → starting goose with args: %s\n", strings.Join(args, " "))
		}
		return runGoose(args)
	},
}

// code ist nur ein Alias für dev
var codeCmd = &cobra.Command{
	Use:   "code [args...]",
	Short: "Alias for dev (goose wrapper)",
	Args:  cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return devCmd.RunE(cmd, args)
	},
}

func init() {
	rootCmd.AddCommand(devCmd)
	rootCmd.AddCommand(codeCmd)
}
