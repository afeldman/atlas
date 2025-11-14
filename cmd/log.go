package cmd

import (
	"fmt"
	"time"

	"github.com/afeldman/mammouth-cli/internal/db"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	logConversation string
	logCommand      string
	logLimit        int
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Show recent messages from the project JSON DB",
	RunE: func(cmd *cobra.Command, args []string) error {
		dbDir := viper.GetString("db_dir")
		store, err := db.OpenOrCreate(dbDir)
		if err != nil {
			return err
		}

		msgs, err := store.ListMessages(logConversation, logCommand, logLimit)
		if err != nil {
			return err
		}

		if len(msgs) == 0 {
			fmt.Println("No messages found.")
			return nil
		}

		for _, m := range msgs {
			ts := m.CreatedAt.Local().Format(time.RFC3339)
			content := m.Content
			if len(content) > 80 {
				content = content[:77] + "..."
			}
			fmt.Printf("%s [%s/%s/%s]: %s", ts, m.Conversation, m.Command, m.Role, content)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(logCmd)
	logCmd.Flags().StringVarP(&logConversation, "conversation", "c", "", "filter by conversation (chat, explain, fix, ...)")
	logCmd.Flags().StringVarP(&logCommand, "command", "k", "", "filter by command (chat, explain, fix, ...)")
	logCmd.Flags().IntVarP(&logLimit, "limit", "n", 20, "max number of entries to show")
}
