package cmd

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/afeldman/mammouth-cli/internal/db"
    "github.com/afeldman/mammouth-cli/internal/llm"
    "github.com/afeldman/mammouth-cli/internal/obsidian"
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var explainFile string
var explainLine int

var explainCmd = &cobra.Command{
    Use:   "explain [prompt]",
    Short: "Explain code and save the explanation as a Markdown note",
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

        var codeSnippet string
        if explainFile != "" {
            data, err := os.ReadFile(explainFile)
            if err != nil {
                return err
            }
            codeSnippet = string(data)
        }

        history, _ := store.GetLastMessages("explain", 5)

        var messages []llm.ChatMessage
        messages = append(messages, llm.ChatMessage{
            Role: "system",
            Content: "You explain code in simple language. " +
                "Highlight important parts and potential issues.",
        })

        for _, m := range history {
            messages = append(messages, llm.ChatMessage{
                Role:    m.Role,
                Content: m.Content,
            })
        }

        if codeSnippet != "" {
            extra := fmt.Sprintf("Please explain this code (file: %s, line focus: %d):\n\n```go\n%s\n```",
                explainFile, explainLine, codeSnippet)
            messages = append(messages, llm.ChatMessage{
                Role:    "user",
                Content: extra,
            })
        }

        messages = append(messages, llm.ChatMessage{
            Role:    "user",
            Content: prompt,
        })

        answer, err := client.Chat(messages, 0.2)
        if err != nil {
            return err
        }

        fmt.Println(strings.TrimSpace(answer.Content))

        if err := store.InsertMessage(&db.Message{
            Conversation: "explain",
            Role:         "user",
            Content:      prompt,
            Command:      "explain",
            FilePath:     explainFile,
            LineFocus:    explainLine,
        }); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save user message:", err)
        }
        if err := store.InsertMessage(&db.Message{
            Conversation: "explain",
            Role:         "assistant",
            Content:      answer.Content,
            Command:      "explain",
            FilePath:     explainFile,
            LineFocus:    explainLine,
        }); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save assistant message:", err)
        }

        vaultPath := viper.GetString("obsidian_vault_path")
        cwd, _ := os.Getwd()
        projectName := filepath.Base(cwd)
        title := "Explain"
        if explainFile != "" {
            title = "Explain-" + filepath.Base(explainFile)
        }

        mdContent := answer.Content
        if explainFile != "" {
            mdContent = fmt.Sprintf("File: `%s`\nLine focus: %d\n\n%s", explainFile, explainLine, answer.Content)
        }

        if notePath, err := obsidian.SaveNote(vaultPath, projectName, title, mdContent); err != nil {
            fmt.Fprintln(os.Stderr, "warning: failed to save Obsidian note:", err)
        } else if notePath != "" {
            fmt.Fprintln(os.Stderr, "Saved Obsidian note at:", notePath)
        }

        return nil
    },
}

func init() {
    rootCmd.AddCommand(explainCmd)
    explainCmd.Flags().StringVar(&explainFile, "file", "", "Code file to explain")
    explainCmd.Flags().IntVar(&explainLine, "line", 0, "Line to focus explanation on")
}
