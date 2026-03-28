package main

// AllTools returns the tool definitions sent to the API.
// Claude reads these descriptions to decide which tool to call.
func AllTools() []ToolDef {
	return []ToolDef{
		{
			Name:        "read_file",
			Description: "Read the contents of a file at the given path. Use this to examine code, configs, docs, or any text file. Returns the full file contents as text.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolPropertySchema{
					"path": {
						Type:        "string",
						Description: "Absolute or relative path to the file to read",
					},
				},
				Required: []string{"path"},
			},
		},
		{
			Name:        "list_files",
			Description: "List files and directories at the given path. Returns a listing similar to 'ls -la' showing names, sizes, and whether each entry is a file or directory. Use this to explore project structure.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolPropertySchema{
					"path": {
						Type:        "string",
						Description: "Directory path to list. Defaults to current directory if empty.",
					},
				},
				Required: []string{"path"},
			},
		},
		{
			Name:        "run_command",
			Description: "Run a shell command and return its stdout and stderr. Use this for running tests, builds, git commands, installing packages, or any CLI operation. Be cautious with destructive commands.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolPropertySchema{
					"command": {
						Type:        "string",
						Description: "The shell command to execute (passed to /bin/sh -c)",
					},
				},
				Required: []string{"command"},
			},
		},
		{
			Name:        "edit_file",
			Description: "Edit a file by replacing an exact string match with new content, OR create a new file if it doesn't exist. For edits: provide path, old_text (exact match), and new_text. For new files: provide path, leave old_text empty, and put full content in new_text.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolPropertySchema{
					"path": {
						Type:        "string",
						Description: "Path to the file to edit or create",
					},
					"old_text": {
						Type:        "string",
						Description: "Exact text to find and replace. Leave empty to create a new file.",
					},
					"new_text": {
						Type:        "string",
						Description: "Text to replace old_text with, or full content for a new file",
					},
				},
				Required: []string{"path", "new_text"},
			},
		},
		{
			Name:        "search_code",
			Description: "Search for a pattern (regex or literal) across files in a directory. Like running 'grep -rn'. Returns matching lines with file paths and line numbers. Great for finding function definitions, usages, imports, TODOs, etc.",
			InputSchema: ToolInputSchema{
				Type: "object",
				Properties: map[string]ToolPropertySchema{
					"pattern": {
						Type:        "string",
						Description: "Regex pattern or literal string to search for",
					},
					"path": {
						Type:        "string",
						Description: "Directory to search in. Defaults to current directory.",
					},
					"file_pattern": {
						Type:        "string",
						Description: "Optional glob to filter files, e.g. '*.go' or '*.js'. Empty means all files.",
					},
				},
				Required: []string{"pattern"},
			},
		},
	}
}
