package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ──────────────────────────────────────────────
// Colors for terminal output
// ──────────────────────────────────────────────

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorDim    = "\033[2m"
	colorBold   = "\033[1m"
)

const systemPrompt = `You are an expert AI coding assistant. You have access to tools that let you read files, explore directories, run shell commands, edit files, and search codebases.

Guidelines:
- Use tools proactively to understand the codebase before making changes.
- When editing code, always read the file first to understand context.
- Run tests or build commands after making changes to verify they work.
- Explain what you're doing and why at each step.
- If a command fails, diagnose the error and try to fix it.
- Be concise but thorough in your explanations.`

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: Set ANTHROPIC_API_KEY environment variable")
		fmt.Println("  export ANTHROPIC_API_KEY=sk-ant-...")
		os.Exit(1)
	}

	model := os.Getenv("AI_CODER_MODEL")
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}

	client := NewClient(apiKey, model)
	tools := AllTools()
	messages := []Message{}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	fmt.Printf("%s%s╔═══════════════════════════════════════╗%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s║         Perceptr Coder Assistant      ║%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s╚═══════════════════════════════════════╝%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("\n%sTools: read_file, list_files, run_command, edit_file, search_code%s\n", colorDim, colorReset)
	fmt.Printf("%sType 'quit' to exit, 'clear' to reset conversation%s\n\n", colorDim, colorReset)

	for {
		fmt.Printf("%s%sYou → %s", colorBold, colorGreen, colorReset)
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())

		switch input {
		case "":
			continue
		case "quit", "exit":
			fmt.Println("\nGoodbye!")
			return
		case "clear":
			messages = []Message{}
			fmt.Println("Conversation cleared.")
			continue
		}

		// Add the user's message
		messages = append(messages, Message{
			Role:    "user",
			Content: input,
		})

		// ── Agentic loop: keep going until Claude stops calling tools ──
		for {
			resp, err := client.Send(systemPrompt, messages, tools)
			if err != nil {
				fmt.Printf("\n%sError: %v%s\n\n", colorYellow, err, colorReset)
				// Remove the failed message so conversation stays valid
				messages = messages[:len(messages)-1]
				break
			}

			// Process response blocks: print text, collect tool calls
			var toolUses []ContentBlock
			var textParts []string

			for _, block := range resp.Content {
				switch block.Type {
				case "text":
					if block.Text != "" {
						textParts = append(textParts, block.Text)
					}
				case "tool_use":
					toolUses = append(toolUses, block)
				}
			}

			// Print any text output
			if len(textParts) > 0 {
				fmt.Printf("\n%s%sClaude →%s %s\n", colorBold, colorCyan, colorReset, strings.Join(textParts, "\n"))
			}

			// Add assistant response to conversation history
			// We need to send back the raw content blocks
			messages = append(messages, Message{
				Role:    "assistant",
				Content: resp.Content,
			})

			// If no tool calls, we're done with this turn
			if resp.StopReason != "tool_use" || len(toolUses) == 0 {
				fmt.Println()
				break
			}

			// Execute each tool and build tool_result blocks
			var toolResults []interface{}

			for _, tool := range toolUses {
				fmt.Printf("\n  %s⚡ %s%s", colorYellow, tool.Name, colorReset)
				printToolArgs(tool.Name, tool.Input)

				result, isError := ExecuteTool(tool.Name, tool.Input)

				// Show a preview of the result
				preview := result
				if len(preview) > 200 {
					preview = preview[:200] + "..."
				}
				if isError {
					fmt.Printf("  %s  ✗ %s%s\n", colorYellow, preview, colorReset)
				} else {
					fmt.Printf("  %s  ✓ %s%s\n", colorDim, preview, colorReset)
				}

				toolResults = append(toolResults, map[string]interface{}{
					"type":        "tool_result",
					"tool_use_id": tool.ID,
					"content":     result,
					"is_error":    isError,
				})
			}

			// Send tool results back to Claude
			messages = append(messages, Message{
				Role:    "user",
				Content: toolResults,
			})

			// Loop continues — Claude will process tool results and may call more tools
		}
	}
}

// printToolArgs shows a brief summary of what the tool is being called with
func printToolArgs(name string, rawInput json.RawMessage) {
	var args map[string]interface{}
	json.Unmarshal(rawInput, &args)

	switch name {
	case "read_file":
		fmt.Printf("(%v)\n", args["path"])
	case "list_files":
		fmt.Printf("(%v)\n", args["path"])
	case "run_command":
		cmd := fmt.Sprintf("%v", args["command"])
		if len(cmd) > 80 {
			cmd = cmd[:80] + "..."
		}
		fmt.Printf("(%s)\n", cmd)
	case "edit_file":
		fmt.Printf("(%v)\n", args["path"])
	case "search_code":
		fmt.Printf("(%v in %v)\n", args["pattern"], args["path"])
	default:
		fmt.Println()
	}
}
