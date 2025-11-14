package obsidian

import (
    "fmt"
    "os"
    "path/filepath"
    "time"
)

func SaveNote(vaultPath, projectName, title, content string) (string, error) {
    if vaultPath == "" {
        return "", nil
    }

    baseDir := filepath.Join(vaultPath, "Dev-Explain", projectName)
    if err := os.MkdirAll(baseDir, 0o755); err != nil {
        return "", err
    }

    ts := time.Now().Format("20060102-150405")
    safeTitle := title
    if safeTitle == "" {
        safeTitle = "Explain"
    }
    fileName := fmt.Sprintf("%s-%s.md", ts, safeTitle)
    path := filepath.Join(baseDir, fileName)

    note := fmt.Sprintf("# %s\n\nDate: %s\nProject: %s\n\n%s\n",
        title,
        time.Now().Format(time.RFC3339),
        projectName,
        content,
    )

    if err := os.WriteFile(path, []byte(note), 0o644); err != nil {
        return "", err
    }

    return path, nil
}
