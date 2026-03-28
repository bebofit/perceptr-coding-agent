# Perceptr Coder

A simple AI coding assistant built in Go, powered by Claude's tool use API.

## What it does

You chat with Claude in your terminal, and it can:


| Tool          | What it does                                  |
| ------------- | --------------------------------------------- |
| `read_file`   | Read any file to understand your code         |
| `list_files`  | Explore directory structure                   |
| `run_command` | Run shell commands (tests, builds, git, etc.) |
| `edit_file`   | Modify existing files or create new ones      |
| `search_code` | Grep your codebase with regex patterns        |


Claude decides which tools to use based on your request. It can chain multiple tools together — for example, reading a file, finding a bug, editing the fix, and running tests to verify.

## Quick Start

```bash
# 1. Get an API key from https://console.anthropic.com
export ANTHROPIC_API_KEY="sk-ant-..."

# 2. Build and run
go build -o perceptr-coder .
./perceptr-coder
```

## Usage

```
You → What files are in this project?
  ⚡ list_files(.)
  ✓ DIR  main.go  client.go  tools.go ...

Claude → This is a Go project with 4 source files...

You → Read main.go and find any bugs
  ⚡ read_file(main.go)
  ✓ package main...
  ⚡ search_code(TODO|FIXME|BUG in .)
  ✓ No matches found.

Claude → I've reviewed main.go. The code looks clean...

You → Create a hello.py that prints fibonacci numbers
  ⚡ edit_file(hello.py)
  ✓ Created file: hello.py (245 bytes)
  ⚡ run_command(python3 hello.py)
  ✓ 1 1 2 3 5 8 13 21 34 55

Claude → Done! I created hello.py and verified it works.
```

## Configuration


| Env Variable        | Default                    | Description            |
| ------------------- | -------------------------- | ---------------------- |
| `ANTHROPIC_API_KEY` | (required)                 | Your Anthropic API key |
| `AI_CODER_MODEL`    | `claude-sonnet-4-20250514` | Model to use           |


## How it works

The core is an **agentic loop**:

```
User message
    ↓
Send to Claude (with tool definitions)
    ↓
Claude responds with text + tool calls
    ↓
Execute tools locally ←──────────┐
    ↓                            │
Send results back to Claude      │
    ↓                            │
Claude responds again ───────────┘
    ↓              (if more tool calls)
Final text response
```

This loop continues until Claude responds with only text (no more tool calls). That's what makes it "agentic" — Claude can chain multiple actions together autonomously.

## Project Structure

```
main.go       → Chat loop + agentic tool loop + terminal UI
client.go     → Anthropic API client (HTTP + JSON)
tools.go      → Tool definitions (name, description, schema)
executor.go   → Tool implementations (the actual Go code that runs)
```

## Next Steps (Ideas)

- **Streaming**: Use the streaming API for token-by-token output
- **Safety prompts**: Ask for confirmation before destructive commands
- **Syntax highlighting**: Use `chroma` to highlight code in responses
- **Cost tracking**: Track token usage and display cost per conversation
- **Conversation save/load**: Persist conversations to disk
- **Custom tools**: Let users define their own tools via config
