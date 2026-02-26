package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Tool is the interface for tools that agents can use
type Tool interface {
	Name() string
	Run(ctx context.Context, input string) (string, error)
	IsEnabled() bool
}

// FilesystemTool provides filesystem access
type FilesystemTool struct {
	enabled      bool
	allowedPaths []string
}

// NewFilesystemTool creates a new filesystem tool
func NewFilesystemTool(enabled bool, allowedPaths []string) *FilesystemTool {
	return &FilesystemTool{
		enabled:      enabled,
		allowedPaths: allowedPaths,
	}
}

// Name returns the tool name
func (t *FilesystemTool) Name() string {
	return "filesystem"
}

// IsEnabled returns if the tool is enabled
func (t *FilesystemTool) IsEnabled() bool {
	return t.enabled
}

// Run executes a filesystem operation
// Input format: "operation:path" e.g. "read:/path/to/file"
func (t *FilesystemTool) Run(ctx context.Context, input string) (string, error) {
	if !t.enabled {
		return "", fmt.Errorf("filesystem tool is disabled")
	}

	// Simple implementation - in production would be more sophisticated
	// with proper parsing of operations like:
	// read:/path, write:/path, list:/path, delete:/path

	return "", fmt.Errorf("filesystem tool not fully implemented")
}

// TerminalTool provides command execution
type TerminalTool struct {
	enabled     bool
	allowedCmds []string
	maxExecTime time.Duration
	savedirSize int
}

// NewTerminalTool creates a new terminal tool
func NewTerminalTool(enabled bool, allowedCmds []string, maxExecSeconds int) *TerminalTool {
	return &TerminalTool{
		enabled:     enabled,
		allowedCmds: allowedCmds,
		maxExecTime: time.Duration(maxExecSeconds) * time.Second,
		savedirSize: 100,
	}
}

// Name returns the tool name
func (t *TerminalTool) Name() string {
	return "terminal"
}

// IsEnabled returns if the tool is enabled
func (t *TerminalTool) IsEnabled() bool {
	return t.enabled
}

// Run executes a terminal command
func (t *TerminalTool) Run(ctx context.Context, input string) (string, error) {
	if !t.enabled {
		return "", fmt.Errorf("terminal tool is disabled")
	}

	// Create context with timeout
	execCtx, cancel := context.WithTimeout(ctx, t.maxExecTime)
	defer cancel()

	// Execute command (simplified - in production would have more validation)
	cmd := exec.CommandContext(execCtx, "sh", "-c", input)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Sprintf("Command failed: %v\nOutput: %s", err, string(output)), nil
	}

	return string(output), nil
}

// GitTool provides git operations
type GitTool struct {
	enabled bool
	workdir string
}

// NewGitTool creates a new git tool
func NewGitTool(enabled bool, workdir string) *GitTool {
	return &GitTool{
		enabled: enabled,
		workdir: workdir,
	}
}

// Name returns the tool name
func (t *GitTool) Name() string {
	return "git"
}

// IsEnabled returns if the tool is enabled
func (t *GitTool) IsEnabled() bool {
	return t.enabled
}

// Run executes a git operation
func (t *GitTool) Run(ctx context.Context, input string) (string, error) {
	if !t.enabled {
		return "", fmt.Errorf("git tool is disabled")
	}

	cmd := exec.CommandContext(ctx, "git", "-C", t.workdir)
	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Sprintf("Git command failed: %v", err), nil
	}

	return string(output), nil
}

// ToolManager manages all available tools
type ToolManager struct {
	tools map[string]Tool
}

// NewToolManager creates a new tool manager
func NewToolManager() *ToolManager {
	return &ToolManager{
		tools: make(map[string]Tool),
	}
}

// Register registers a tool
func (m *ToolManager) Register(tool Tool) {
	m.tools[tool.Name()] = tool
}

// GetTool returns a tool by name
func (m *ToolManager) GetTool(name string) (Tool, error) {
	tool, ok := m.tools[name]
	if !ok {
		return nil, fmt.Errorf("tool %s not found", name)
	}
	return tool, nil
}

// ListTools returns all available tools
func (m *ToolManager) ListTools() []string {
	var names []string
	for name := range m.tools {
		names = append(names, name)
	}
	return names
}

// RunTool runs a tool
func (m *ToolManager) RunTool(ctx context.Context, name string, input string) (string, error) {
	tool, err := m.GetTool(name)
	if err != nil {
		return "", err
	}

	if !tool.IsEnabled() {
		return "", fmt.Errorf("tool %s is disabled", name)
	}

	return tool.Run(ctx, input)
}

// IsValidPath checks if a path is allowed
func IsValidPath(path string, allowedPaths []string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	if len(allowedPaths) == 0 {
		// If empty, home directory is allowed
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return false
		}
		return filepath.HasPrefix(absPath, homeDir)
	}

	for _, allowed := range allowedPaths {
		absAllowed, err := filepath.Abs(allowed)
		if err != nil {
			continue
		}
		if filepath.HasPrefix(absPath, absAllowed) {
			return true
		}
	}

	return false
}

// HasPrefix is a helper to check path prefixes safely
func HasPrefix(path, prefix string) bool {
	return len(path) >= len(prefix) && path[:len(prefix)] == prefix
}
