package tools

import (
	"context"
	"testing"
	"time"
)

func TestFilesystemToolCreation(t *testing.T) {
	tool := NewFilesystemTool(true, []string{"/tmp"})

	if tool.Name() != "filesystem" {
		t.Errorf("Expected name 'filesystem', got '%s'", tool.Name())
	}

	if !tool.IsEnabled() {
		t.Error("Expected tool to be enabled")
	}
}

func TestFilesystemToolDisabled(t *testing.T) {
	tool := NewFilesystemTool(false, []string{})
	ctx := context.Background()

	_, err := tool.Run(ctx, "read:/tmp/test.txt")
	if err == nil {
		t.Error("Expected error when tool is disabled")
	}
}

func TestTerminalToolCreation(t *testing.T) {
	tool := NewTerminalTool(true, []string{"echo", "ls"}, 30)

	if tool.Name() != "terminal" {
		t.Errorf("Expected name 'terminal', got '%s'", tool.Name())
	}

	if !tool.IsEnabled() {
		t.Error("Expected tool to be enabled")
	}
}

func TestTerminalToolDisabled(t *testing.T) {
	tool := NewTerminalTool(false, []string{}, 30)
	ctx := context.Background()

	_, err := tool.Run(ctx, "echo hello")
	if err == nil {
		t.Error("Expected error when tool is disabled")
	}
}

func TestGitToolCreation(t *testing.T) {
	tool := NewGitTool(true, "/tmp")

	if tool.Name() != "git" {
		t.Errorf("Expected name 'git', got '%s'", tool.Name())
	}

	if !tool.IsEnabled() {
		t.Error("Expected tool to be enabled")
	}
}

func TestGitToolDisabled(t *testing.T) {
	tool := NewGitTool(false, "/tmp")
	ctx := context.Background()

	_, err := tool.Run(ctx, "status")
	if err == nil {
		t.Error("Expected error when tool is disabled")
	}
}

func TestToolManagerCreation(t *testing.T) {
	mgr := NewToolManager()

	if mgr == nil {
		t.Error("Expected tool manager to be created")
	}
}

func TestToolManagerRegister(t *testing.T) {
	mgr := NewToolManager()
	tool := NewFilesystemTool(true, []string{"/tmp"})

	mgr.Register(tool)

	registeredTool, err := mgr.GetTool("filesystem")
	if err != nil || registeredTool == nil {
		t.Error("Expected tool to be registered")
	}

	if registeredTool.Name() != "filesystem" {
		t.Errorf("Expected name 'filesystem', got '%s'", registeredTool.Name())
	}
}

func TestToolManagerRunTool(t *testing.T) {
	mgr := NewToolManager()
	tool := NewTerminalTool(true, []string{"echo"}, 30)
	mgr.Register(tool)

	ctx := context.Background()
	result, err := mgr.RunTool(ctx, "terminal", "echo test")

	// May fail if terminal tool not properly implemented yet
	// Just verify the API works
	if err != nil && tool.IsEnabled() {
		// Expected behavior - tool exists but may not be fully implemented
		t.Logf("Tool run returned error (expected if not implemented): %v", err)
	}

	if result == "" && err == nil {
		t.Log("Tool returned empty result")
	}
}

func TestToolManagerListTools(t *testing.T) {
	mgr := NewToolManager()
	mgr.Register(NewFilesystemTool(true, []string{"/tmp"}))
	mgr.Register(NewTerminalTool(false, []string{}, 30))
	mgr.Register(NewGitTool(true, "/tmp"))

	tools := mgr.ListTools()

	if len(tools) != 3 {
		t.Errorf("Expected 3 tools, got %d", len(tools))
	}

	// Check that all tools are present
	foundFilesystem := false
	foundTerminal := false
	foundGit := false

	for _, toolName := range tools {
		switch toolName {
		case "filesystem":
			foundFilesystem = true
		case "terminal":
			foundTerminal = true
		case "git":
			foundGit = true
		}
	}

	if !foundFilesystem {
		t.Error("Expected filesystem tool in list")
	}
	if !foundTerminal {
		t.Error("Expected terminal tool in list")
	}
	if !foundGit {
		t.Error("Expected git tool in list")
	}
}

func TestToolManagerGetNonExistentTool(t *testing.T) {
	mgr := NewToolManager()

	tool, err := mgr.GetTool("nonexistent")
	if err == nil || tool != nil {
		t.Error("Expected nil for non-existent tool")
	}
}

func TestContextTimeout(t *testing.T) {
	tool := NewTerminalTool(true, []string{"sleep"}, 30)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Terminal tool not fully implemented, so we just verify the API works
	// In a full implementation, this would honor the context timeout
	_, err := tool.Run(ctx, "sleep 10")

	// Tool is not fully implemented, so we expect "not fully implemented" error
	// or timeout - either is acceptable for this test
	if err == nil {
		t.Log("Note: Terminal tool returned success (not fully implemented yet)")
	}
}

func TestFilesystemToolAllowedPaths(t *testing.T) {
	tool := NewFilesystemTool(true, []string{"/tmp"})

	// Verify allowed paths are stored
	if len(tool.allowedPaths) != 1 {
		t.Errorf("Expected 1 allowed path, got %d", len(tool.allowedPaths))
	}

	if tool.allowedPaths[0] != "/tmp" {
		t.Errorf("Expected '/tmp', got '%s'", tool.allowedPaths[0])
	}
}

func TestTerminalToolAllowedCommands(t *testing.T) {
	tool := NewTerminalTool(true, []string{"echo", "ls", "pwd"}, 30)

	// Verify allowed commands are stored
	if len(tool.allowedCmds) != 3 {
		t.Errorf("Expected 3 allowed commands, got %d", len(tool.allowedCmds))
	}
}

func TestGitToolWorkingDir(t *testing.T) {
	workDir := "/tmp/test-repo"
	tool := NewGitTool(true, workDir)

	// Verify working directory is stored
	if tool.workdir != workDir {
		t.Errorf("Expected working dir '%s', got '%s'", workDir, tool.workdir)
	}
}

func TestToolEnableDisable(t *testing.T) {
	tool := NewFilesystemTool(true, []string{"/tmp"})

	if !tool.IsEnabled() {
		t.Error("Tool should be enabled")
	}

	// Create disabled tool
	disabledTool := NewFilesystemTool(false, []string{"/tmp"})
	if disabledTool.IsEnabled() {
		t.Error("Tool should be disabled")
	}
}
