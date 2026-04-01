package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode"

	"github.com/clank/th/internal/db"
)

// Asker is the interface for AI queries. Enables mocking in tests.
type Asker interface {
	Ask(question string) (*db.AskResult, error)
	IsAvailable() bool
}

// ClaudeCLI implements Asker using the claude CLI subprocess.
type ClaudeCLI struct {
	path string
}

func New() *ClaudeCLI {
	path, err := exec.LookPath("claude")
	if err != nil {
		return &ClaudeCLI{path: ""}
	}
	return &ClaudeCLI{path: path}
}

func (c *ClaudeCLI) IsAvailable() bool {
	return c.path != ""
}

const systemPrompt = `You are a CLI documentation assistant for th, a terminal command reference
for people new to the terminal. Respond with ONLY valid JSON.

Rules:
- "name" fields: plain English ("find files by name", not "find -name")
- "command" fields: real, runnable commands with common arguments
- "description": one sentence, under 80 chars, no jargon
- "safety_warning": include for any destructive command (rm, kill, etc.)
- Aim for 5-15 commands per response, grouped by task`

func (c *ClaudeCLI) Ask(question string) (*db.AskResult, error) {
	if !c.IsAvailable() {
		return nil, fmt.Errorf("Claude Code not found. Install it to enable Ask mode.")
	}

	sanitized := sanitizeInput(question)

	userPrompt := fmt.Sprintf(`The user asked: "%s"

Research this and respond with JSON:
{
  "tool_name": "<primary tool that answers this>",
  "description": "<one-line description>",
  "answer_commands": [
    {"name": "<task>", "command": "<runnable command>", "description": "<what it does>"}
  ],
  "related_tools": ["<other tools worth knowing>"]
}`, sanitized)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Use exec.Command with arguments, never sh -c
	cmd := exec.CommandContext(ctx, c.path, "--print", "--system-prompt", systemPrompt, userPrompt)

	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("Claude timed out after 60 seconds. Try again?")
		}
		return nil, fmt.Errorf("Claude failed: %w", err)
	}

	// Extract JSON from response (Claude may wrap in markdown fences)
	jsonStr := extractJSON(string(output))

	var result db.AskResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("couldn't parse Claude's response as JSON: %w", err)
	}

	if result.ToolName == "" {
		return nil, fmt.Errorf("Claude returned empty tool name")
	}

	return &result, nil
}

// sanitizeInput strips control characters from user input
func sanitizeInput(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !unicode.IsControl(r) || r == '\n' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// extractJSON attempts to find JSON object in a string that may contain markdown fences
func extractJSON(s string) string {
	s = strings.TrimSpace(s)

	// Strip markdown code fences if present
	if strings.HasPrefix(s, "```") {
		lines := strings.Split(s, "\n")
		// Remove first and last fence lines
		start := 1
		end := len(lines)
		for i := len(lines) - 1; i >= 0; i-- {
			if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				end = i
				break
			}
		}
		s = strings.Join(lines[start:end], "\n")
		s = strings.TrimSpace(s)
	}

	// Find the JSON object boundaries
	start := strings.Index(s, "{")
	if start == -1 {
		return s
	}
	// Find matching closing brace
	depth := 0
	for i := start; i < len(s); i++ {
		if s[i] == '{' {
			depth++
		} else if s[i] == '}' {
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s[start:]
}
