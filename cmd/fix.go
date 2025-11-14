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

var (
    fixFile   string
    fixDryRun bool
)

var fixCmd = &cobra.Command{
    Use:   "fix --file path.go [prompt]",
    Short: "Ask the model to rewrite a file (full-file patch) and optionally apply it",
    Args:  cobra.ArbitraryArgs,
    RunE: func(cmd *cobra.Command, args []string) error {
        if fixFile == "" {
            return fmt.Errorf("--file is required")
        }
        if len(args) == 0 {
            return fmt.Errorf("please provide a prompt (what to fix/refactor)")
        }
        prompt := strings.Join(args, " ")

        data, err := os.ReadFile(fixFile)
        if err != nil {
            return err
        }
        original := string(data)

        client, err := llm.NewClient()
        if err != nil {
            return err
        }

        dbDir := viper.GetString("db_dir")
        store, err := db.OpenOrCreate(dbDir)
        if err != nil {
            return err
        }

        history, _ := store.GetLastMessages("fix", 5)

        var messages []llm.ChatMessage
        messages = append(messages, llm.ChatMessage{
            Role: "system",
            Content: "You are a refactoring assistant. You receive a full Go source file and a " +
                "user instruction. You MUST respond with ONLY the full updated file content, " +
                "inside a single fenced code block starting with ```go and ending with ``` and " +
                "no other text.",
        })

        for _, m := range history {
            messages = append(messages, llm.ChatMessage{
                Role:    m.Role,
                Content: m.Content,
            })
        }

        messages = append(messages, llm.ChatMessage{
            Role:    "user",
            Content: fmt.Sprintf("Here is the current file %s:\n```go\n%s\n```", fixFile, original),
        })

        messages = append(messages, llm.ChatMessage{
            Role:    "user",
            Content: prompt,
        })

        answer, err := client.Chat(messages, 0.1)
        if err != nil {
            return err
        }

        updated, err := extractGoCodeBlock(answer.Content)
        if err != nil {
            return err
        }

        if fixDryRun {
            fmt.Println("====== NEW FILE CONTENT (dry-run) ======")
            fmt.Println(updated)
        } else {
            backup := fixFile + ".bak"
            if err := os.WriteFile(backup, []byte(original), 0o644); err != nil {
                return fmt.Errorf("failed to create backup: %w", err)
            }
            if err := os.WriteFile(fixFile, []byte(updated), 0o644); err != nil {
                return fmt.Errorf("failed to write updated file: %w", err)
            }
            fmt.Println("Updated file written. Backup created at", backup)
        }

        if err := store.InsertMessage(&db.Message{
            Conversation: "fix",
            Role:         "user",
            Content:      prompt,
            Command:      "fix",
            FilePath:     fixFile,
        }); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save user message:", err)
        }
        if err := store.InsertMessage(&db.Message{
            Conversation: "fix",
            Role:         "assistant",
            Content:      answer.Content,
            Command:      "fix",
            FilePath:     fixFile,
        }); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save assistant message:", err)
        }

        return nil
    },
}

func init() {
    rootCmd.AddCommand(fixCmd)
    fixCmd.Flags().StringVar(&fixFile, "file", "", "file to refactor/fix")
    fixCmd.Flags().BoolVar(&fixDryRun, "dry-run", false, "print the new file instead of writing it")
}

// extractGoCodeBlock extracts the first ```go ... ``` block from the LLM response.
func extractGoCodeBlock(s string) (string, error) {
    start := strings.Index(s, "```go")
    if start == -1 {
        return "", fmt.Errorf("no ```go block found in response")
    }
    start += len("```go")
    end := strings.Index(s[start:], "```")
    if end == -1 {
        return "", fmt.Errorf("no closing ``` found for go block")
    }
    code := s[start : start+end]
    return strings.TrimSpace(code), nil
}
