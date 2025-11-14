package cmd

import (
    "fmt"
    "os"
    "strings"

    "github.com/afeldman/mammouth-cli/internal/db"
    "github.com/afeldman/mammouth-cli/internal/llm"
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var chatTemperature float32

var chatCmd = &cobra.Command{
    Use:   "chat [prompt]",
    Short: "Chat with the coding assistant",
    Args:  cobra.ArbitraryArgs,
    RunE: func(cmd *cobra.Command, args []string) error {
        if len(args) == 0 {
            return fmt.Errorf("please provide a prompt")
        }
        prompt := strings.Join(args, " ")

        client, err := llm.NewClient()
        if err != nil {
            return err
        }

        dbDir := viper.GetString("db_dir")
        store, err := db.OpenOrCreate(dbDir)
        if err != nil {
            return err
        }

        history, _ := store.GetLastMessages("chat", 10)

        var messages []llm.ChatMessage
        messages = append(messages, llm.ChatMessage{
            Role: "system",
            Content: "You are an AI pair programmer. Be concise, show ready-to-paste code. " +
                "If you change files, describe the concrete edits.",
        })

        for _, m := range history {
            messages = append(messages, llm.ChatMessage{
                Role:    m.Role,
                Content: m.Content,
            })
        }

        messages = append(messages, llm.ChatMessage{
            Role:    "user",
            Content: prompt,
        })

        answer, err := client.Chat(messages, chatTemperature)
        if err != nil {
            return err
        }

        fmt.Println(strings.TrimSpace(answer.Content))

        if err := store.InsertMessage(&db.Message{
            Conversation: "chat",
            Role:         "user",
            Content:      prompt,
            Command:      "chat",
        }); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save user message:", err)
        }
        if err := store.InsertMessage(&db.Message{
            Conversation: "chat",
            Role:         "assistant",
            Content:      answer.Content,
            Command:      "chat",
        }); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save assistant message:", err)
        }

        return nil
    },
}

func init() {
    rootCmd.AddCommand(chatCmd)
    chatCmd.Flags().Float32Var(&chatTemperature, "temp", 0.2, "Temperature for the model")
}
