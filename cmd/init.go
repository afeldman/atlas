package cmd

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var initCmd = &cobra.Command{
    Use:   "init",
    Short: "Initialize mcli in the current project",
    RunE: func(cmd *cobra.Command, args []string) error {
        cwd, err := os.Getwd()
        if err != nil {
            return err
        }

        dbDir := viper.GetString("db_dir")
        if dbDir == "" {
            dbDir = ".mcli"
        }
        path := filepath.Join(cwd, dbDir)

        if _, err := os.Stat(path); err == nil {
            fmt.Println("mcli project already initialized at", path)
            return nil
        }

        if err := os.MkdirAll(path, 0o755); err != nil {
            return err
        }

        fmt.Println("Initialized mcli project at", path)
        return nil
    },
}

func init() {
    rootCmd.AddCommand(initCmd)
}
