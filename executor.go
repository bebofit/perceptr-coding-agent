package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ──────────────────────────────────────────────
// Input structs for each tool
// ──────────────────────────────────────────────

type ReadFileInput struct {
	Path string `json:"path"`
}

type ListFilesInput struct {
	Path string `json:"path"`
}

type RunCommandInput struct {
	Command string `json:"command"`
}

type EditFileInput struct {
	Path    string `json:"path"`
	OldText string `json:"old_text"`
	NewText string `json:"new_text"`
}

type SearchCodeInput struct {
	Pattern     string `json:"pattern"`
	Path        string `json:"path"`
	FilePattern string `json:"file_pattern"`
}

// ──────────────────────────────────────────────
// ExecuteTool dispatches to the right handler
// ──────────────────────────────────────────────

func ExecuteTool(name string, rawInput json.RawMessage) (string, bool) {
	switch name {
	case "read_file":
		return execReadFile(rawInput)
	case "list_files":
		return execListFiles(rawInput)
	case "run_command":
		return execRunCommand(rawInput)
	case "edit_file":
		return execEditFile(rawInput)
	case "search_code":
		return execSearchCode(rawInput)
	default:
		return fmt.Sprintf("Unknown tool: %s", name), true
	}
}

// ──────────────────────────────────────────────
// Tool implementations
// ──────────────────────────────────────────────

func execReadFile(rawInput json.RawMessage) (string, bool) {
	var input ReadFileInput
	if err := json.Unmarshal(rawInput, &input); err != nil {
		return fmt.Sprintf("Invalid input: %v", err), true
	}

	data, err := os.ReadFile(input.Path)
	if err != nil {
		return fmt.Sprintf("Error reading file: %v", err), true
	}

	// Truncate very large files
	content := string(data)
	if len(content) > 50000 {
		content = content[:50000] + "\n\n... [truncated, file too large] ..."
	}

	return content, false
}

func execListFiles(rawInput json.RawMessage) (string, bool) {
	var input ListFilesInput
	if err := json.Unmarshal(rawInput, &input); err != nil {
		return fmt.Sprintf("Invalid input: %v", err), true
	}

	path := input.Path
	if path == "" {
		path = "."
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return fmt.Sprintf("Error listing directory: %v", err), true
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Directory: %s\n\n", path))

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		typeStr := "FILE"
		if entry.IsDir() {
			typeStr = "DIR "
		}

		sizeStr := fmt.Sprintf("%8d", info.Size())
		if entry.IsDir() {
			sizeStr = "       -"
		}

		sb.WriteString(fmt.Sprintf("  %s  %s  %s\n", typeStr, sizeStr, entry.Name()))
	}

	return sb.String(), false
}

func execRunCommand(rawInput json.RawMessage) (string, bool) {
	var input RunCommandInput
	if err := json.Unmarshal(rawInput, &input); err != nil {
		return fmt.Sprintf("Invalid input: %v", err), true
	}

	cmd := exec.Command("/bin/sh", "-c", input.Command)
	output, err := cmd.CombinedOutput()

	result := string(output)
	if len(result) > 30000 {
		result = result[:30000] + "\n\n... [truncated] ..."
	}

	if err != nil {
		result += fmt.Sprintf("\n[exit error: %v]", err)
		return result, false // not a tool error, just a non-zero exit
	}

	return result, false
}

func execEditFile(rawInput json.RawMessage) (string, bool) {
	var input EditFileInput
	if err := json.Unmarshal(rawInput, &input); err != nil {
		return fmt.Sprintf("Invalid input: %v", err), true
	}

	// CREATE mode: old_text is empty → write new file
	if input.OldText == "" {
		// Ensure parent directories exist
		dir := filepath.Dir(input.Path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Sprintf("Error creating directories: %v", err), true
			}
		}

		if err := os.WriteFile(input.Path, []byte(input.NewText), 0644); err != nil {
			return fmt.Sprintf("Error writing file: %v", err), true
		}
		return fmt.Sprintf("Created file: %s (%d bytes)", input.Path, len(input.NewText)), false
	}

	// EDIT mode: find and replace
	data, err := os.ReadFile(input.Path)
	if err != nil {
		return fmt.Sprintf("Error reading file: %v", err), true
	}

	content := string(data)
	count := strings.Count(content, input.OldText)

	if count == 0 {
		return "Error: old_text not found in file. Make sure it matches exactly (including whitespace).", true
	}
	if count > 1 {
		return fmt.Sprintf("Error: old_text found %d times. It must be unique. Add more surrounding context to make it unique.", count), true
	}

	newContent := strings.Replace(content, input.OldText, input.NewText, 1)
	if err := os.WriteFile(input.Path, []byte(newContent), 0644); err != nil {
		return fmt.Sprintf("Error writing file: %v", err), true
	}

	return fmt.Sprintf("Edited %s: replaced %d bytes with %d bytes", input.Path, len(input.OldText), len(input.NewText)), false
}

func execSearchCode(rawInput json.RawMessage) (string, bool) {
	var input SearchCodeInput
	if err := json.Unmarshal(rawInput, &input); err != nil {
		return fmt.Sprintf("Invalid input: %v", err), true
	}

	path := input.Path
	if path == "" {
		path = "."
	}

	// Build grep command
	args := []string{"-rn", "--color=never"}

	if input.FilePattern != "" {
		args = append(args, "--include="+input.FilePattern)
	}

	// Exclude common noise directories
	for _, exclude := range []string{".git", "node_modules", "vendor", "__pycache__", ".venv"} {
		args = append(args, "--exclude-dir="+exclude)
	}

	args = append(args, input.Pattern, path)

	cmd := exec.Command("grep", args...)
	output, err := cmd.CombinedOutput()
	result := string(output)

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "No matches found.", false
		}
		return fmt.Sprintf("Search error: %v\n%s", err, result), true
	}

	// Limit results
	lines := strings.Split(result, "\n")
	if len(lines) > 100 {
		result = strings.Join(lines[:100], "\n") + fmt.Sprintf("\n\n... [%d more matches truncated] ...", len(lines)-100)
	}

	return result, false
}
