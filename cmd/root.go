package cmd

import (
    "fmt"
    "os"
    "path/filepath"

    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
    Use:   "mcli",
    Short: "mcli – Mammouth/Claude Dev CLI",
    Long:  "mcli is a small developer CLI using Mammouth (Claude) for coding assistance.",
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    cobra.OnInitialize(initConfig)

    rootCmd.PersistentFlags().StringVar(
        &cfgFile,
        "config",
        "",
        "config file (default is $HOME/.config/mcli/config.yaml)",
    )
}

func initConfig() {
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        home, err := os.UserHomeDir()
        if err != nil {
            fmt.Fprintln(os.Stderr, "cannot determine home dir:", err)
            os.Exit(1)
        }
        configDir := filepath.Join(home, ".config", "mcli")
        _ = os.MkdirAll(configDir, 0o755)

        viper.AddConfigPath(configDir)
        viper.SetConfigName("config")
        viper.SetConfigType("yaml")
    }

    viper.SetEnvPrefix("MCLI")
    viper.AutomaticEnv()

    viper.SetDefault("api_base", "https://api.mammouth.ai/v1")
    viper.SetDefault("api_key_env", "MAMMOUTH_API_KEY")
    viper.SetDefault("default_model", "claude-3.5-sonnet")
    viper.SetDefault("obsidian_vault_path", "")
    viper.SetDefault("db_dir", ".mcli")

    _ = viper.ReadInConfig()
}
