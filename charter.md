# th — Project Charter

**Project:** th (Terminal Helper)
**Type:** Terminal TUI Application
**Language:** Go
**Date:** 2026-03-29 (updated 2026-04-03)
**Status:** Active

---

## Mission

Build a terminal-native command reference library that keeps your CLI knowledge organized, searchable, and up to date — powered by Claude for zero-effort maintenance. Designed for people learning the terminal, not just power users.

## Problem

People new to the terminal (and even experienced users) accumulate CLI tools but struggle to remember commands, flags, and shortcuts. The existing help ecosystem fails:

- **`man` pages** are exhaustive reference docs — terrible for quick lookup
- **`--help`** varies wildly in quality and format across tools
- **`tldr`** has coverage gaps, no interactivity, no personalization
- **`navi`** requires learning a custom format and depends on fzf
- **`cheat.sh`** requires network and returns noisy Stack Overflow answers

Users end up with scattered notes, stale aliases, and frequent context-switching to browsers.

## Solution

**th** is a single-binary TUI app that maintains a personal, searchable catalog of every CLI tool you use. It differentiates on three axes:

1. **Miller column browsing** — Categories, tools, and commands in a three-pane layout. Navigate with arrow keys or vim bindings. See everything at a glance.

2. **Ask Claude** — Don't know which tool to use? `th ask "how do I find large files?"` and Claude returns structured, runnable commands you can save to your library.

3. **Discovery catalog** — Browse 200+ tools organized by category to discover tools you didn't know existed. Add any of them to your library.

## Key Decisions

### Language: Go (not Zig)
- Bubbletea/Lipgloss ecosystem provides a polished TUI with less code
- `modernc.org/sqlite` gives pure-Go SQLite (no CGo, still a single binary)
- Faster iteration cycle for a v1

### Storage: SQLite with FTS5
- Full-text search across tools and commands via FTS5 virtual tables
- ACID transactions eliminate corruption risks
- WAL mode for better concurrency
- Porter stemming + unicode61 tokenizer for smart matching
- Triggers keep FTS indexes synchronized automatically

### TUI: Bubbletea + Lipgloss (not raw ANSI)
- Miller column layout: Categories → Tools → Commands
- Lipgloss for styled rendering
- Bubbles for text input and spinner components
- Alt-screen mode preserves terminal content

### Claude Integration: Subprocess (not API)
- Shells out to `claude --print` — no API keys, no HTTP client, no auth management
- Returns structured JSON with tool name, commands, descriptions, and safety warnings
- Falls back gracefully when Claude isn't installed (browse mode works offline)

### Discovery: Embedded Catalog
- 200+ CLI tools in an embedded `catalog.json`
- Browse by category or search to find new tools
- Separate from the user's personal library

### CLI Commands: Focused Set
- `th` — launch TUI
- `th ask "question"` — ask Claude, optionally save to library
- `th search <query>` — FTS5 search from the command line
- `th export <tool>` — export as JSON
- `th doctor` — check setup

## Scope

### In Scope (v1.0)
- Interactive TUI: Miller column browser with categories, tools, and commands
- Ask screen: ask Claude questions from within the TUI (Ctrl-A)
- CLI commands: ask, search, export, doctor
- SQLite storage with FTS5 full-text search
- Claude-powered ask (with graceful offline fallback)
- Clipboard integration (pbcopy on macOS, wl-copy/xclip on Linux)
- Run-in-terminal: execute commands directly from the TUI
- Starter library with 15+ categories and dozens of beginner-friendly tools
- Discovery catalog with 200+ tools
- Responsive Miller column layout
- Help overlay

### Out of Scope (future versions)
- `th add <tool>` — Claude-powered tool addition from CLI
- `th update` — staleness detection and automatic refresh
- Shell hotkey integration (Ctrl-H overlay mode)
- Team/shared libraries
- Direct LLM API calls (opt-in, requires user API key)
- Natural language search ("how do I undo a git commit?")
- Auto-discovery of tools in $PATH

## Success Criteria

- Time from "I need to look up a command" to having it: < 5 seconds
- Time to ask Claude and save a result: < 30 seconds
- Zero external runtime dependencies (single binary, pure Go SQLite)
- Works on macOS and Linux terminals

## Technical Stack

| Component | Choice | Rationale |
|---|---|---|
| Language | Go | Fast iteration, rich TUI ecosystem, single binary |
| TUI | Bubbletea + Lipgloss | Elm architecture, styled rendering, alt-screen |
| Storage | SQLite (modernc.org/sqlite) | FTS5, ACID, single file, pure Go, zero config |
| Search | FTS5 with porter tokenizer | Fuzzy/prefix matching, BM25 ranking |
| AI | Claude Code CLI (`claude --print`) | No API keys, structured JSON output, graceful fallback |
| Clipboard | pbcopy / wl-copy / xclip | Platform-native clipboard access |

## File Structure

```
terminalHelper/
  charter.md              This document
  SPEC.md                 Product specification
  main.go                 Entry point, CLI arg parsing, subcommands
  go.mod / go.sum         Go module definition
  internal/
    claude/
      claude.go           Claude CLI integration, prompts, JSON parsing
    db/
      db.go               SQLite wrapper, schema, FTS5, queries
      seed.go             Starter library data (categories + tools)
    tui/
      app.go              Bubbletea model, styles, state machine
      screens.go          Miller column navigation + input handling
      view.go             View rendering (Miller columns, Ask, Discover, Help)
      discover.go         Discovery catalog (embedded catalog.json)
      clipboard.go        Clipboard + run-in-terminal helpers
      catalog.json        200+ CLI tools for discovery browsing
  data/
    catalog.json          Source catalog data
```
