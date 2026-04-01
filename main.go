package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/clank/th/internal/claude"
	"github.com/clank/th/internal/db"
	"github.com/clank/th/internal/tui"
)

func main() {
	dbPath := os.Getenv("TH_DB")
	if dbPath == "" {
		dbPath = db.DefaultDBPath()
	}

	// Parse args
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {
		case "--help", "-h":
			printHelp()
			return
		case "--version", "-v":
			fmt.Println("th v0.1.0")
			return
		case "ask":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "Usage: th ask \"your question\"")
				os.Exit(1)
			}
			question := strings.Join(args[1:], " ")
			runAsk(dbPath, question)
			return
		case "search":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "Usage: th search <query>")
				os.Exit(1)
			}
			query := strings.Join(args[1:], " ")
			runSearch(dbPath, query)
			return
		case "export":
			toolName := ""
			if len(args) > 1 {
				toolName = args[1]
			}
			runExport(dbPath, toolName)
			return
		case "doctor":
			runDoctor()
			return
		}
	}

	// Launch TUI
	runTUI(dbPath)
}

func runTUI(dbPath string) {
	database, err := db.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// Seed starter data if database is empty
	if !database.HasTools() {
		if err := database.Seed(); err != nil {
			fmt.Fprintf(os.Stderr, "Error seeding database: %v\n", err)
			os.Exit(1)
		}
	}

	asker := claude.New()
	model := tui.NewModel(database, asker)

	p := tea.NewProgram(model, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// If user pressed 'x' to exit with a command, print it
	if m, ok := finalModel.(tui.Model); ok && m.ExitCommand != "" {
		fmt.Println(m.ExitCommand)
	}
}

func runAsk(dbPath string, question string) {
	asker := claude.New()
	if !asker.IsAvailable() {
		fmt.Fprintln(os.Stderr, "Claude Code not found in $PATH.")
		fmt.Fprintln(os.Stderr, "Install it: https://docs.anthropic.com/en/docs/claude-code")
		fmt.Fprintln(os.Stderr, "\nBrowse mode (th) works offline without Claude.")
		os.Exit(1)
	}

	fmt.Printf("Asking Claude: %s\n\n", question)

	result, err := asker.Ask(question)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Tool: %s\n", result.ToolName)
	fmt.Printf("  %s\n\n", result.Description)

	for _, cmd := range result.AnswerCommands {
		fmt.Printf("  %-24s %s\n", cmd.Name, cmd.Command)
		if cmd.Description != "" {
			fmt.Printf("  %-24s %s\n", "", cmd.Description)
		}
	}

	if len(result.RelatedTools) > 0 {
		fmt.Printf("\nRelated: %s\n", strings.Join(result.RelatedTools, ", "))
	}

	// Offer to save
	fmt.Print("\nSave to library? [y/N] ")
	var answer string
	fmt.Scanln(&answer)
	if strings.ToLower(answer) == "y" {
		database, err := db.Open(dbPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
			os.Exit(1)
		}
		defer database.Close()

		catID, _ := database.GetOrCreateCategory("My Answers", 99)
		if err := database.SaveAskResult(*result, catID); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Saved %s to library!\n", result.ToolName)
	}
}

func runSearch(dbPath string, query string) {
	database, err := db.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	if !database.HasTools() {
		database.Seed()
	}

	tools, err := database.SearchTools(query)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error searching: %v\n", err)
		os.Exit(1)
	}

	if len(tools) == 0 {
		fmt.Println("No results. Try \"th ask\" to ask Claude.")
		return
	}

	for _, t := range tools {
		count, _ := database.GetCommandCount(t.ID)
		fmt.Printf("  %-16s %-40s %d commands\n", t.Name, t.Description, count)
	}
}

func runExport(dbPath string, toolName string) {
	database, err := db.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	if toolName == "" {
		// Export all - just list for now
		fmt.Fprintln(os.Stderr, "Usage: th export <tool>")
		os.Exit(1)
	}

	tool, err := database.GetToolByName(toolName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Tool not found: %s\n", toolName)
		os.Exit(1)
	}

	commands, err := database.GetCommands(tool.ID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading commands: %v\n", err)
		os.Exit(1)
	}

	type exportCmd struct {
		Name          string `json:"name"`
		Command       string `json:"command"`
		Description   string `json:"description"`
		Group         string `json:"group,omitempty"`
		SafetyWarning string `json:"safety_warning,omitempty"`
	}

	type exportTool struct {
		Name        string      `json:"name"`
		Description string      `json:"description"`
		Commands    []exportCmd `json:"commands"`
	}

	et := exportTool{
		Name:        tool.Name,
		Description: tool.Description,
	}
	for _, c := range commands {
		et.Commands = append(et.Commands, exportCmd{
			Name:          c.Name,
			Command:       c.Cmd,
			Description:   c.Description,
			Group:         c.CmdGroup,
			SafetyWarning: c.SafetyWarning,
		})
	}

	out, _ := json.MarshalIndent(et, "", "  ")
	fmt.Println(string(out))
}

func runDoctor() {
	fmt.Println("th doctor — checking your setup\n")

	// Check Claude
	asker := claude.New()
	if asker.IsAvailable() {
		fmt.Println("  ✓ Claude Code found")
	} else {
		fmt.Println("  ✗ Claude Code not found (Ask/Add/Update won't work)")
	}

	// Check clipboard
	if _, err := os.Executable(); err == nil {
		fmt.Println("  ✓ Binary is executable")
	}

	// Check DB path
	dbPath := os.Getenv("TH_DB")
	if dbPath == "" {
		dbPath = db.DefaultDBPath()
	}
	if _, err := os.Stat(dbPath); err == nil {
		fmt.Printf("  ✓ Database exists at %s\n", dbPath)
	} else {
		fmt.Printf("  ○ No database yet (will be created on first run at %s)\n", dbPath)
	}

	fmt.Println()
}

func printHelp() {
	fmt.Println(`th — Terminal Helper

A discovery-first terminal reference for learning what's possible.

Usage:
  th                          Launch TUI (browse tools by category)
  th ask "question"           Ask Claude about a terminal task
  th search <query>           Search across all tools and commands
  th export <tool>            Export a tool as JSON
  th doctor                   Check your setup
  th --help                   Show this help
  th --version                Show version

In the TUI:
  ↑/↓   Navigate        Enter  Select/expand
  /     Search filter    c      Copy command
  Ctrl-A  Ask Claude     ?      Help
  Esc   Back             q      Quit`)
}
