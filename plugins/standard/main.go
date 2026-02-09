// Package main provides the standard tools plugin for smoaicli.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/smorand/smoaicli/pkg/plugin"
)

// StandardProvider implements the plugin.Provider interface.
type StandardProvider struct {
	logger plugin.Logger
}

// NewProvider creates a new standard tools provider.
// This function is exported and called by the plugin loader.
func NewProvider(logger plugin.Logger) plugin.Provider {
	return &StandardProvider{
		logger: logger,
	}
}

// Name returns the provider name.
func (p *StandardProvider) Name() string {
	return "standard"
}

// Initialize initializes the provider.
func (p *StandardProvider) Initialize(_ context.Context) error {
	p.logger.Info().Msg("Standard tools plugin initialized")
	return nil
}

// Close closes the provider.
func (p *StandardProvider) Close(_ context.Context) error {
	return nil
}

// RequiresApproval returns true because these tools can modify the system.
func (p *StandardProvider) RequiresApproval() bool {
	return true
}

// Tools returns the list of available tools.
func (p *StandardProvider) Tools(_ context.Context) ([]plugin.ToolDefinition, error) {
	return []plugin.ToolDefinition{
		{
			Name:        "execute",
			Description: "Execute a program on the local system",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The command to execute",
					},
					"args": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "Arguments to pass to the command",
					},
					"working_dir": map[string]any{
						"type":        "string",
						"description": "Working directory for the command (optional)",
					},
					"timeout": map[string]any{
						"type":        "integer",
						"description": "Timeout in seconds (default: 60)",
					},
				},
				"required": []string{"command"},
			},
		},
		{
			Name:        "file_size",
			Description: "Get the size of a file in bytes",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "file_line_count",
			Description: "Get the number of lines in a file",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "file_read",
			Description: "Read a file's contents, optionally specifying line range",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file",
					},
					"start_line": map[string]any{
						"type":        "integer",
						"description": "Starting line number (1-based, optional)",
					},
					"end_line": map[string]any{
						"type":        "integer",
						"description": "Ending line number (inclusive, optional)",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "file_write",
			Description: "Write content to a file, replacing existing content",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Content to write",
					},
				},
				"required": []string{"path", "content"},
			},
		},
		{
			Name:        "file_append",
			Description: "Append content to the end of a file",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Content to append",
					},
				},
				"required": []string{"path", "content"},
			},
		},
		{
			Name:        "file_patch",
			Description: "Apply a unified diff patch to a file",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file to patch",
					},
					"patch": map[string]any{
						"type":        "string",
						"description": "The unified diff patch content",
					},
				},
				"required": []string{"path", "patch"},
			},
		},
		{
			Name:        "file_delete",
			Description: "Delete a file",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the file to delete",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "dir_list",
			Description: "List contents of a directory",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the directory",
					},
					"recursive": map[string]any{
						"type":        "boolean",
						"description": "Whether to list recursively (default: false)",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "dir_make",
			Description: "Create a directory (and parent directories if needed)",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the directory to create",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "dir_remove",
			Description: "Remove a directory",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Path to the directory to remove",
					},
					"recursive": map[string]any{
						"type":        "boolean",
						"description": "Whether to remove recursively (default: false)",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "current_datetime",
			Description: "Get the current date and time",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"format": map[string]any{
						"type":        "string",
						"description": "Time format (default: RFC3339). Options: RFC3339, Unix, Date, Time, DateTime",
					},
					"timezone": map[string]any{
						"type":        "string",
						"description": "Timezone (default: local). Examples: UTC, America/New_York, Europe/Paris",
					},
				},
			},
		},
		{
			Name:        "get_cwd",
			Description: "Get the current working directory",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
	}, nil
}

// Execute executes a tool.
func (p *StandardProvider) Execute(ctx context.Context, toolName string, arguments string) (*plugin.ToolResult, error) {
	var args map[string]any
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("invalid arguments: %w", err)), nil
	}

	switch toolName {
	case "execute":
		return p.executeCommand(ctx, args)
	case "file_size":
		return p.fileSize(args)
	case "file_line_count":
		return p.fileLineCount(args)
	case "file_read":
		return p.fileRead(args)
	case "file_write":
		return p.fileWrite(args)
	case "file_append":
		return p.fileAppend(args)
	case "file_patch":
		return p.filePatch(ctx, args)
	case "file_delete":
		return p.fileDelete(args)
	case "dir_list":
		return p.dirList(args)
	case "dir_make":
		return p.dirMake(args)
	case "dir_remove":
		return p.dirRemove(args)
	case "current_datetime":
		return p.currentDatetime(args)
	case "get_cwd":
		return p.getCwd()
	default:
		return plugin.NewErrorResult(fmt.Errorf("unknown tool: %s", toolName)), nil
	}
}

func (p *StandardProvider) executeCommand(ctx context.Context, args map[string]any) (*plugin.ToolResult, error) {
	command, _ := args["command"].(string)
	if command == "" {
		return plugin.NewErrorResult(fmt.Errorf("command is required")), nil
	}

	var cmdArgs []string
	if argsRaw, ok := args["args"].([]any); ok {
		for _, a := range argsRaw {
			if s, ok := a.(string); ok {
				cmdArgs = append(cmdArgs, s)
			}
		}
	}

	timeout := 60
	if t, ok := args["timeout"].(float64); ok {
		timeout = int(t)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, cmdArgs...)

	if workDir, ok := args["working_dir"].(string); ok && workDir != "" {
		cmd.Dir = workDir
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return plugin.NewErrorResult(fmt.Errorf("command timed out after %d seconds", timeout)), nil
		}
		return &plugin.ToolResult{
			Content: fmt.Sprintf("Command failed: %v\nOutput:\n%s", err, string(output)),
			IsError: true,
		}, nil
	}

	return plugin.NewToolResult(string(output)), nil
}

func (p *StandardProvider) fileSize(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)
	info, err := os.Stat(path)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to stat file: %w", err)), nil
	}

	if info.IsDir() {
		return plugin.NewErrorResult(fmt.Errorf("path is a directory, not a file")), nil
	}

	return plugin.NewToolResult(fmt.Sprintf("%d", info.Size())), nil
}

func (p *StandardProvider) fileLineCount(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)
	file, err := os.Open(path)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to open file: %w", err)), nil
	}
	defer file.Close()

	count := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		count++
	}

	if err := scanner.Err(); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("error reading file: %w", err)), nil
	}

	return plugin.NewToolResult(fmt.Sprintf("%d", count)), nil
}

func (p *StandardProvider) fileRead(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)
	startLine := 0
	endLine := 0

	if s, ok := args["start_line"].(float64); ok {
		startLine = int(s)
	}
	if e, ok := args["end_line"].(float64); ok {
		endLine = int(e)
	}

	file, err := os.Open(path)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to open file: %w", err)), nil
	}
	defer file.Close()

	// If no line range specified, read entire file
	if startLine == 0 && endLine == 0 {
		content, err := io.ReadAll(file)
		if err != nil {
			return plugin.NewErrorResult(fmt.Errorf("failed to read file: %w", err)), nil
		}
		return plugin.NewToolResult(string(content)), nil
	}

	// Read specific line range
	var result strings.Builder
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		if startLine > 0 && lineNum < startLine {
			continue
		}
		if endLine > 0 && lineNum > endLine {
			break
		}
		fmt.Fprintf(&result, "%d: %s\n", lineNum, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("error reading file: %w", err)), nil
	}

	return plugin.NewToolResult(result.String()), nil
}

func (p *StandardProvider) fileWrite(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	content, _ := args["content"].(string)

	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)

	// Create parent directories if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to create directory: %w", err)), nil
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to write file: %w", err)), nil
	}

	return plugin.NewToolResult(fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path)), nil
}

func (p *StandardProvider) fileAppend(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	content, _ := args["content"].(string)

	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to open file: %w", err)), nil
	}
	defer file.Close()

	n, err := file.WriteString(content)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to append to file: %w", err)), nil
	}

	return plugin.NewToolResult(fmt.Sprintf("Successfully appended %d bytes to %s", n, path)), nil
}

func (p *StandardProvider) filePatch(ctx context.Context, args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	patch, _ := args["patch"].(string)

	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}
	if patch == "" {
		return plugin.NewErrorResult(fmt.Errorf("patch is required")), nil
	}

	path = expandPath(path)

	// Create a temporary file for the patch
	tmpFile, err := os.CreateTemp("", "patch-*.diff")
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to create temp file: %w", err)), nil
	}
	defer os.Remove(tmpFile.Name())

	if _, writeErr := tmpFile.WriteString(patch); writeErr != nil {
		tmpFile.Close()
		return plugin.NewErrorResult(fmt.Errorf("failed to write patch: %w", writeErr)), nil
	}
	tmpFile.Close()

	// Apply the patch using the patch command
	cmd := exec.CommandContext(ctx, "patch", "-u", path, "-i", tmpFile.Name())
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &plugin.ToolResult{
			Content: fmt.Sprintf("Patch failed: %v\nOutput:\n%s", err, string(output)),
			IsError: true,
		}, nil
	}

	return plugin.NewToolResult(fmt.Sprintf("Successfully patched %s\n%s", path, string(output))), nil
}

func (p *StandardProvider) fileDelete(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)

	info, err := os.Stat(path)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to stat path: %w", err)), nil
	}

	if info.IsDir() {
		return plugin.NewErrorResult(fmt.Errorf("path is a directory, use dir_remove instead")), nil
	}

	if err := os.Remove(path); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to delete file: %w", err)), nil
	}

	return plugin.NewToolResult(fmt.Sprintf("Successfully deleted %s", path)), nil
}

func (p *StandardProvider) dirList(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)
	recursive, _ := args["recursive"].(bool)

	var result strings.Builder

	if recursive {
		err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			relPath, _ := filepath.Rel(path, p)
			if relPath == "." {
				return nil
			}
			typeStr := "file"
			if info.IsDir() {
				typeStr = "dir"
			}
			fmt.Fprintf(&result, "%s [%s] %d bytes\n", relPath, typeStr, info.Size())
			return nil
		})
		if err != nil {
			return plugin.NewErrorResult(fmt.Errorf("failed to walk directory: %w", err)), nil
		}
	} else {
		entries, err := os.ReadDir(path)
		if err != nil {
			return plugin.NewErrorResult(fmt.Errorf("failed to read directory: %w", err)), nil
		}

		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			typeStr := "file"
			if entry.IsDir() {
				typeStr = "dir"
			}
			fmt.Fprintf(&result, "%s [%s] %d bytes\n", entry.Name(), typeStr, info.Size())
		}
	}

	if result.Len() == 0 {
		return plugin.NewToolResult("(empty directory)"), nil
	}

	return plugin.NewToolResult(result.String()), nil
}

func (p *StandardProvider) dirMake(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)

	if err := os.MkdirAll(path, 0o755); err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to create directory: %w", err)), nil
	}

	return plugin.NewToolResult(fmt.Sprintf("Successfully created directory %s", path)), nil
}

func (p *StandardProvider) dirRemove(args map[string]any) (*plugin.ToolResult, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return plugin.NewErrorResult(fmt.Errorf("path is required")), nil
	}

	path = expandPath(path)
	recursive, _ := args["recursive"].(bool)

	info, err := os.Stat(path)
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to stat path: %w", err)), nil
	}

	if !info.IsDir() {
		return plugin.NewErrorResult(fmt.Errorf("path is not a directory")), nil
	}

	if recursive {
		if err := os.RemoveAll(path); err != nil {
			return plugin.NewErrorResult(fmt.Errorf("failed to remove directory: %w", err)), nil
		}
	} else {
		if err := os.Remove(path); err != nil {
			return plugin.NewErrorResult(fmt.Errorf("failed to remove directory (use recursive=true for non-empty directories): %w", err)), nil
		}
	}

	return plugin.NewToolResult(fmt.Sprintf("Successfully removed directory %s", path)), nil
}

func (p *StandardProvider) getCwd() (*plugin.ToolResult, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return plugin.NewErrorResult(fmt.Errorf("failed to get current working directory: %w", err)), nil
	}
	return plugin.NewToolResult(cwd), nil
}

func (p *StandardProvider) currentDatetime(args map[string]any) (*plugin.ToolResult, error) {
	format, _ := args["format"].(string)
	timezone, _ := args["timezone"].(string)

	var loc *time.Location
	var err error

	if timezone != "" && timezone != "local" {
		loc, err = time.LoadLocation(timezone)
		if err != nil {
			return plugin.NewErrorResult(fmt.Errorf("invalid timezone: %w", err)), nil
		}
	} else {
		loc = time.Local
	}

	now := time.Now().In(loc)

	var result string
	switch strings.ToLower(format) {
	case "unix":
		result = strconv.FormatInt(now.Unix(), 10)
	case "date":
		result = now.Format("2006-01-02")
	case "time":
		result = now.Format("15:04:05")
	case "datetime":
		result = now.Format("2006-01-02 15:04:05")
	case "rfc3339", "":
		result = now.Format(time.RFC3339)
	default:
		// Try to use as a custom format
		result = now.Format(format)
	}

	return plugin.NewToolResult(result), nil
}

// expandPath expands ~ to home directory.
func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	return path
}
