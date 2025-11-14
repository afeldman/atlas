package cmd

import (
	"fmt"

	"github.com/afeldman/mammouth-cli/internal/db"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var historyConversation string

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show full conversation history for a given conversation",
	RunE: func(cmd *cobra.Command, args []string) error {
		if historyConversation == "" {
			historyConversation = "chat"
		}

		dbDir := viper.GetString("db_dir")
		store, err := db.OpenOrCreate(dbDir)
		if err != nil {
			return err
		}

		msgs, err := store.ListMessages(historyConversation, "", 0)
		if err != nil {
			return err
		}

		if len(msgs) == 0 {
			fmt.Println("No messages for conversation:", historyConversation)
			return nil
		}

		fmt.Printf("Conversation: %s", historyConversation)
		for _, m := range msgs {
			prefix := "USER"
			if m.Role == "assistant" {
				prefix = "ASSISTANT"
			} else if m.Role == "system" {
				prefix = "SYSTEM"
			}
			fmt.Printf("---- %s ----%s", prefix, m.Content)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(historyCmd)
	historyCmd.Flags().StringVarP(&historyConversation, "conversation", "c", "chat", "conversation to show (chat, explain, fix, ...)")
}
