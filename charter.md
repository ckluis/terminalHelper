# terminalHelper — Project Charter

**Project:** terminalHelper
**Type:** Terminal TUI Application
**Language:** Zig (0.14+)
**Date:** 2026-03-29
**Status:** Active

---

## Mission

Build a terminal-native command reference library that keeps your CLI knowledge organized, searchable, and up to date — powered by Claude for zero-effort maintenance.

## Problem

Terminal power users accumulate dozens of CLI tools. Each has its own flags, subcommands, shortcuts, and conventions. The existing help ecosystem fails:

- **`man` pages** are exhaustive reference docs — terrible for quick lookup
- **`--help`** varies wildly in quality and format across tools
- **`tldr`** has coverage gaps, no interactivity, no personalization
- **`navi`** requires learning a custom format and depends on fzf
- **`cheat.sh`** requires network and returns noisy Stack Overflow answers

Users end up with scattered notes, stale aliases, and frequent context-switching to browsers. No tool solves the **staleness problem** — command references go out of date as tools evolve, and nobody maintains them.

## Solution

**terminalHelper** is a single-binary TUI app that maintains a personal, searchable catalog of every CLI tool you use. It differentiates on three axes:

1. **Instant search** — SQLite with FTS5 full-text search. Type and results appear. Fuzzy matching, cross-tool command search, BM25 ranking.

2. **Claude-powered automation** — Adding a tool is one command: `terminalHelper add ripgrep`. Claude researches the tool and populates all commands, flags, and shortcuts. No manual data entry.

3. **Automatic updates** — `terminalHelper update` checks every tool for staleness, invokes Claude to refresh outdated entries, and shows a diff before applying. This is the killer feature: your reference library stays current without effort.

## Key Decisions

### Storage: SQLite (not JSON)
- FTS5 enables real search (fuzzy, prefix, phrase, boolean, cross-tool)
- ACID transactions eliminate corruption risks
- No file locking, atomic write hacks, or backup files needed
- Schema migrations via versioned DDL
- JSON remains the interchange format for import/export

### Claude Integration: Subprocess (not API)
- Shells out to `claude --print` — no API keys, no HTTP client, no auth management
- Claude Code can use tools, search the web, read repos — far more capable than raw API
- Falls back gracefully: prints the prompt to stdout for manual LLM use when Claude isn't installed
- Model-agnostic fallback means the tool works with any LLM

### TUI: Raw ANSI (not a TUI library)
- Zero external dependencies beyond SQLite
- Full control over rendering, input handling, and terminal compatibility
- Single static binary, compiles fast, runs anywhere

### Adding Tools: CLI-only (not in-TUI)
- `terminalHelper add <tool>` from the terminal, not a multi-phase TUI wizard
- The v1 flow (type URL -> see prompt -> copy -> paste to LLM -> copy response -> paste back) was 6 steps
- The v2 flow (`terminalHelper add ripgrep` -> confirm) is 2 steps
- TUI raw mode makes subprocess interaction awkward; normal terminal mode is better

### Editing: $EDITOR (not inline)
- `terminalHelper edit <tool>` exports to temp JSON, opens in $EDITOR, re-imports
- No complex inline editing UI in the TUI

### Starter Library: Small (3 tools, not 12)
- Ships with git, tmux, curl — just enough to demonstrate the format
- First-run experience immediately showcases `terminalHelper update`
- Dogfoods the Claude integration from minute one

## Scope

### In Scope (v1.0)
- Interactive TUI: list view with FTS5 search, detail view with command table, help overlay
- CLI commands: add, update, edit, delete, import, export, search, list, migrate
- SQLite storage with FTS5 full-text search
- Claude-powered add and update (with graceful fallback)
- Staleness detection (version hash + time-based)
- Update diff preview with add/remove/change summary
- Batch update across all tools
- Clipboard integration (OSC 52 + platform fallback)
- Starter library (git, tmux, curl)
- Responsive layout (60-120+ columns)
- Cross-terminal compatibility (iTerm2, Terminal.app, Alacritty, tmux, etc.)

### Out of Scope (future versions)
- Shell hotkey integration (Ctrl-H overlay mode)
- Team/shared libraries
- Direct LLM API calls (opt-in, requires user API key)
- Natural language search ("how do I undo a git commit?")
- Auto-discovery of tools in $PATH
- Usage analytics / frequently-looked-up commands surfaced first
- Plugin system

## Success Criteria

- Time from "I need to look up a command" to having it: < 5 seconds
- Time to add a new tool to the library: < 30 seconds (with Claude)
- Zero external runtime dependencies (single binary + vendored SQLite)
- Works on any terminal supporting basic ANSI (80x24 minimum)
- Update cycle for entire library: < 5 minutes for 20 tools

## Technical Stack

| Component | Choice | Rationale |
|---|---|---|
| Language | Zig 0.14+ | Fast compilation, C interop for SQLite, no runtime |
| Storage | SQLite (vendored amalgamation) | FTS5, ACID, single file, zero config |
| Search | FTS5 with porter tokenizer | Fuzzy/prefix/phrase matching, BM25 ranking |
| TUI | Raw ANSI escape codes | Zero deps, full control, universal terminal support |
| AI | Claude Code CLI (`claude --print`) | No API keys, web research, graceful fallback |
| Clipboard | OSC 52 + pbcopy/xclip fallback | Works in tmux, SSH, most terminals |

## File Structure

```
terminalHelper/
  charter.md              This document
  SPEC.md                 Complete product specification
  build.zig               Build configuration (vendors SQLite)
  build.zig.zon           Package manifest
  vendor/
    sqlite3/
      sqlite3.c           SQLite amalgamation
      sqlite3.h
  src/
    main.zig              Entry point, CLI arg parsing
    app.zig               TUI state machine, screen routing, main loop
    terminal.zig          Raw mode, ANSI helpers, input parsing, clipboard
    ui.zig                Drawing primitives (boxes, text, colors, lists)
    db.zig                SQLite wrapper, schema, migrations, queries
    claude.zig            Claude CLI integration, prompts, response parsing
    json.zig              JSON import/export, validation
    screens/
      list.zig            Home screen — tool browser with FTS5 search
      detail.zig          Tool detail — command table with search/copy
      help.zig            Help overlay
    starter.zig           Compiled-in starter data (git, tmux, curl)
```
