# th — Product Specification

**Version:** 3.0
**Date:** 2026-04-03
**Status:** Final (reflects implemented code)

---

## Table of Contents

1. [Problem Statement](#1-problem-statement)
2. [Product Vision](#2-product-vision)
3. [User Personas](#3-user-personas)
4. [Feature Specification](#4-feature-specification)
5. [Information Architecture](#5-information-architecture)
6. [UX Design](#6-ux-design)
7. [Screen Specifications](#7-screen-specifications)
8. [Data Architecture](#8-data-architecture)
9. [System Architecture](#9-system-architecture)
10. [Claude Integration](#10-claude-integration)
11. [Search Architecture](#11-search-architecture)
12. [CLI Interface](#12-cli-interface)
13. [Edge Cases & Error Handling](#13-edge-cases--error-handling)
14. [Future Roadmap](#14-future-roadmap)

---

## 1. Problem Statement

People new to the terminal accumulate CLI tools but struggle to remember commands, flags, and shortcuts. The existing help ecosystem fails:

- **`man` pages** are exhaustive reference docs — terrible for quick lookup.
- **`--help` output** varies wildly in quality and format across tools.
- **`tldr`** provides curated examples but has coverage gaps, no interactivity, and no personalization.
- **`navi`** requires learning a custom cheatsheet format and depends on fzf.
- **`cheat.sh`** requires network connectivity and returns noisy Stack Overflow answers.

**The core pain:** There is no unified, interactive, offline-first tool that lets users maintain a personal command reference library with instant search and a way to ask questions in plain English.

---

## 2. Product Vision

**th** is a terminal-native command reference library — a personal, searchable catalog of CLI tools organized by category, with a built-in AI assistant for answering terminal questions. Designed for people learning the terminal, not just power users.

### Design Principles

1. **Discovery-first** — Miller column layout lets you browse by category, discover tools you didn't know existed, and drill into commands.
2. **Ask, don't search** — Don't know which tool to use? Ask Claude in plain English and get runnable commands back.
3. **Offline-first** — The TUI and all browsing work without network. Claude is only needed for the Ask feature.
4. **Terminal-native** — Feels at home in the terminal. Follows established TUI conventions. Works in any modern terminal.
5. **Zero friction** — Single binary, auto-creates database on first run, ships with a starter library.

---

## 3. User Personas

### Primary: The Learner
- New to the terminal or recently adopted new tools (docker, git, etc.)
- Wants to build muscle memory for common commands
- Benefits from seeing all available commands at a glance organized by task
- Values discoverability and clear, jargon-free descriptions

### Secondary: The Tool Collector
- Uses 20-50 CLI tools regularly
- Has been burned by forgetting flags for rsync, ffmpeg, awk, etc.
- Wants a single place to search all their tools
- Values speed and keyboard-driven workflow

---

## 4. Feature Specification

### F1: Miller Column Browser (Home Screen)
- Three-pane layout: Categories → Tools → Commands
- Navigate between columns with arrow keys or `h`/`l`
- Navigate within columns with `↑`/`↓` or `k`/`j`
- Jump to top/bottom with `g`/`G`
- Column widths auto-calculated based on content
- Active column header highlighted in purple; inactive columns dimmed
- Semi-active cursor (white bold) shown in non-focused columns

### F2: Tool Registry (SQLite)
- SQLite database storing categories, tools, and their commands
- FTS5 virtual tables for full-text search across tools and commands
- Each tool has: name, description, category, GitHub URL, tags, source, access count
- Each command has: name, command, description, usage example, group, safety warning
- Database auto-created on first run with full schema + starter library

### F3: Ask Claude (TUI + CLI)
- **TUI:** Press `Ctrl-A` to enter Ask screen. Type a question, press Enter.
- **CLI:** `th ask "how do I find large files?"`
- Claude returns structured JSON: tool name, description, commands, related tools
- Results displayed with navigable command list
- Copy (`c`), run (`r`), or exit-with-command (`x`) on any result
- Save results to "My Answers" category with Enter
- Graceful fallback when Claude not installed (shows error, browse mode still works)

### F4: Discovery Catalog
- Embedded catalog of 800+ CLI tools from terminaltrove.com
- Press `d` to enter Discover screen
- Browse tools by category or search by typing
- Select a tool and press Enter to add it via Claude
- Added tools go to "Discovered" category

### F5: Command Actions
- **Copy** (`c`): Copy the command to system clipboard
- **Run** (`r`): Open the command in a new terminal window
- **Exit with command** (`x`): Quit th and print the command to stdout (for shell integration)
- Safety warnings shown with ⚠ icon for destructive commands

### F6: Starter Library
- Ships with 15+ categories: Getting Started, Files & Folders, Text Editors, Version Control, etc.
- Dozens of beginner-friendly tools with plain-English command names
- Seeds on first run when database is empty
- Designed for terminal newcomers — descriptions avoid jargon

### F7: CLI Search
- `th search <query>` — FTS5 search from the command line
- Short queries (1-2 chars): SQL LIKE prefix match on tool name
- Longer queries (3+ chars): FTS5 MATCH with auto `*` suffix for prefix matching
- Results show tool name, description, and command count

### F8: Export
- `th export <tool>` — export a single tool as formatted JSON to stdout
- Includes all commands with name, command, description, group, and safety warning

### F9: Doctor
- `th doctor` — check that the environment is set up correctly
- Verifies: Claude Code in PATH, binary executable, database exists/will be created

### F10: Help Overlay
- Press `?` from any screen to show keybinding reference
- Lists all TUI keybindings: navigation, copy, run, discover, ask, help, quit
- Press any key to close

---

## 5. Information Architecture

```
th
|
+-- Home (Miller Columns)
|   |-- Column 1: Categories (from SQLite)
|   |-- Column 2: Tools (filtered by selected category)
|   |-- Column 3: Commands (for selected tool, grouped by cmd_group)
|   +-- Status bar: keybinding hints or status messages
|
+-- Ask Claude
|   |-- Text input for question
|   |-- Spinner while waiting
|   |-- Result: tool name, commands, related tools
|   +-- Save to library
|
+-- Discover
|   |-- Category list (from embedded catalog)
|   |-- Tool list (filtered by category or search)
|   +-- Add tool via Claude
|
+-- Help Overlay
    +-- Keybinding reference
```

### Navigation Model

```
                     Ctrl-A
  Home ─────────────────────> Ask Claude
    |                              |
    |          d                   | Esc
    +──────────────> Discover      |
    |                    |         |
    | Esc                | Esc     |
    <────────────────────+─────────+

  ? from any screen ──> Help Overlay ──> any key closes
```

---

## 6. UX Design

### 6.1 Visual Language

**Color palette (256-color):**

| Element | Color | Style |
|---|---|---|
| Title / active column header | Purple (99) | Bold |
| Logo (⌁ th) | Pink (212) | Bold |
| Selected item | Bright white (255) on purple (57) | Bold |
| Semi-active cursor | Bright white (255) | Bold |
| Commands | Green (78) | Normal |
| Descriptions | Dim white (245) | Normal |
| Group headers | Cyan (86) | Bold |
| Key hints | Yellow (220) | Bold |
| Warnings / errors | Red (196) | Bold |
| Success | Green (78) | Bold |
| Separators | Dark gray (237) | Normal |
| Status bar | Black (0) on purple (99) | Normal |

**Layout:**
- Miller columns with dynamic widths based on content
- Columns separated by `│` separators
- Horizontal `─` borders between header and content
- Section headers in commands column with `─` underlines

### 6.2 Typography

- Dim text for descriptions and breadcrumbs
- Bold for titles, selected items, and active elements
- Green for command strings
- Cyan for group/section headers
- Yellow for keybinding hints in status bar

---

## 7. Screen Specifications

### 7.1 Home Screen (Miller Columns)

```
 Categories      │ Tools           │ Commands
 ────────────────┼─────────────────┼─────────────────────────
 Getting Started │ Terminal Basics  │ Essential concepts...
 Files & Folders │ find            │
 Text Editors    │ ls              │ Navigation
 Text & Search   │ mkdir           │ ──────────
 Remote & SSH    │                 │  where am I?     pwd
 Version Control │                 │  go to a folder  cd Docs
 ...             │                 │  go home         cd ~
                 │                 │
 ────────────────┼─────────────────┼─────────────────────────
 ←→ columns  ↑↓ nav  c copy  r run  d discover  Ctrl-A ask  ? help  q quit
```

**Column 1 (Categories):** Lists all categories from the database, sorted by `sort_order`. Shows category name only.

**Column 2 (Tools):** Shows tools in the selected category, sorted by access count (descending), then name. Shows tool name. If the category has additional tools in the discovery catalog, shows a "+N more (d)" link at the bottom.

**Column 3 (Commands):** Shows the selected tool's description at the top, then commands grouped by `cmd_group` with section headers. Each command shows name (dim) and command string (green). The selected command expands to show its description below, plus safety warning if present.

**Keybindings:**

| Input | Action |
|---|---|
| `←` / `h` | Move to left column |
| `→` / `l` / `Enter` | Move to right column |
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `Tab` | Cycle columns (0 → 1 → 2 → 0) |
| `g` | Jump to top of current column |
| `G` | Jump to bottom of current column |
| `c` | Copy selected command to clipboard (commands column) |
| `r` | Run selected command in new terminal (commands column) |
| `x` | Quit and print command to stdout (commands column) |
| `d` | Open Discover screen |
| `Ctrl-A` | Open Ask Claude screen |
| `?` | Show help overlay |
| `Esc` | Move left column, or quit if at column 0 |
| `q` | Quit |

### 7.2 Ask Claude Screen

```
 ⌁ th › Ask Claude
 ──────────────────────────────────────────

  Ask: how do I find large files?

  Example: how do I find large files?
```

After Claude responds:

```
 ⌁ th › Ask Claude
 ──────────────────────────────────────────

  find-large-files    Find files over a certain size

  find large files          find / -size +100M
  find by modified date     find . -mtime -7
  sort by size              du -sh * | sort -rh
  ...

  Related: fd, ncdu, dust

  Press Enter to save
 ──────────────────────────────────────────
 ↑↓ nav  c copy  r run  Enter save  Esc back
```

**Keybindings:**

| Input | Action |
|---|---|
| `Enter` (input mode) | Submit question to Claude |
| `Enter` (result mode) | Save result to "My Answers" |
| `↑` / `k` | Navigate results up |
| `↓` / `j` | Navigate results down |
| `c` | Copy selected command |
| `r` | Run selected command in terminal |
| `x` | Exit with command |
| `Esc` | Back to home (clears input) |

**States:**
1. **Input** — Text input focused, waiting for question
2. **Loading** — Spinner shown, "Asking Claude..." message
3. **Result** — Navigable command list with save option
4. **Error** — Error message with Esc to go back
5. **Saved** — Green "✓ Saved to library!" confirmation

### 7.3 Discover Screen

```
 ⌁ th › Discover  865 tools
 Search: type to search...
 ──────────────────────────────────────────

  Automation              12 tools
  Backup                   8 tools
  Cloud                   15 tools
  ...

 ──────────────────────────────────────────
 45 categories  ↑↓ nav  Enter browse  type search  Esc back
```

After selecting a category:

```
 ⌁ th › Discover › Cloud  15 tools
 Search:
 ──────────────────────────────────────────

  aws-cli              AWS command line interface
  gcloud               Google Cloud SDK
  terraform            Infrastructure as code
  ...

 ──────────────────────────────────────────
 15 tools  ↑↓ nav  Enter add via Claude  Esc back
```

**Modes:**
1. **Category list** — Browse catalog categories
2. **Tool list** — Browse tools within a category
3. **Search results** — Filtered by typed query (searches name and description)

**Keybindings:**

| Input | Action |
|---|---|
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `g` / `G` | Jump to top / bottom |
| `Enter` (categories) | Drill into selected category |
| `Enter` (tools) | Add selected tool via Claude |
| `Backspace` | Delete last search character |
| Any letter/number | Append to search, filter results |
| `Esc` | Back one level, or back to home |

### 7.4 Help Overlay

```
  th — Help

  ←/→  Switch columns
  ↑/↓  Move up/down
  c    Copy command to clipboard
  r    Run in new terminal window
  x    Exit th, output command
  d    Discover 865 tools from terminaltrove.com
  Ctrl-A Ask Claude
  ?    Toggle help
  q    Quit

  Press any key to close
```

---

## 8. Data Architecture

### 8.1 SQLite Schema

```sql
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tools (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE,
    description TEXT NOT NULL DEFAULT '',
    category_id INTEGER REFERENCES categories(id),
    github_url TEXT DEFAULT '',
    tags TEXT DEFAULT '[]',
    added_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    access_count INTEGER NOT NULL DEFAULT 0,
    version_hint TEXT DEFAULT NULL,
    source TEXT NOT NULL DEFAULT 'starter'
);

CREATE TABLE IF NOT EXISTS commands (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tool_id INTEGER NOT NULL REFERENCES tools(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    command TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    usage_example TEXT NOT NULL DEFAULT '',
    cmd_group TEXT DEFAULT NULL,
    safety_warning TEXT DEFAULT NULL,
    UNIQUE(tool_id, name, command)
);

CREATE TABLE IF NOT EXISTS schema_version (
    version INTEGER NOT NULL,
    applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS app_state (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
```

### 8.2 FTS5 Virtual Tables

```sql
CREATE VIRTUAL TABLE IF NOT EXISTS tools_fts USING fts5(
    name, description, tags,
    content='tools', content_rowid='id',
    tokenize='porter unicode61'
);

CREATE VIRTUAL TABLE IF NOT EXISTS commands_fts USING fts5(
    name, command, description,
    content='commands', content_rowid='id',
    tokenize='porter unicode61'
);
```

FTS indexes are kept synchronized via `AFTER INSERT`, `AFTER DELETE`, and `AFTER UPDATE` triggers on both the `tools` and `commands` tables.

The `porter unicode61` tokenizer provides:
- **Porter stemming:** "searching" matches "search"
- **Unicode normalization:** Handles accented characters
- **Case-insensitive:** Built into the tokenizer

### 8.3 Go Type Definitions

```go
type Category struct {
    ID        int64
    Name      string
    SortOrder int
    ToolCount int  // populated by queries, not stored
}

type Tool struct {
    ID          int64
    Name        string
    Description string
    CategoryID  int64
    GithubURL   string
    Tags        string
    Source      string
    AccessCount int
    Commands    []Command
}

type Command struct {
    ID            int64
    ToolID        int64
    Name          string
    Cmd           string
    Description   string
    UsageExample  string
    CmdGroup      string
    SafetyWarning string
}

type AskResult struct {
    ToolName       string   `json:"tool_name"`
    Description    string   `json:"description"`
    AnswerCommands []AskCmd `json:"answer_commands"`
    RelatedTools   []string `json:"related_tools"`
}

type AskCmd struct {
    Name        string `json:"name"`
    Command     string `json:"command"`
    Description string `json:"description"`
}
```

### 8.4 Storage Details

- **Default path:** `~/.config/th/th.db`
- **Override:** `TH_DB` environment variable
- **WAL mode:** Enabled via pragma on connection
- **Foreign keys:** Enabled via pragma on connection
- **Auto-creation:** Database and parent directory created on first `Open()` if missing
- **Seeding:** Starter library inserted when `HasTools()` returns false

### 8.5 Starter Library Categories

| Category | Sort Order | Description |
|---|---|---|
| Getting Started | 0 | Terminal basics, navigation, shortcuts |
| Cmux | 1 | Terminal multiplexer commands |
| Files & Folders | 2 | File management |
| Text Editors | 3 | vim, nano, etc. |
| Text & Search | 4 | grep, sed, awk, etc. |
| Remote & SSH | 5 | SSH, SCP, remote access |
| Archives & Compression | 6 | tar, zip, etc. |
| Networking | 7 | curl, wget, etc. |
| Data & JSON | 8 | jq, csvkit, etc. |
| System & Process | 9 | ps, top, kill, etc. |
| Permissions & Security | 10 | chmod, chown, etc. |
| Version Control | 11 | git |
| Terminal Workflow | 12 | tmux, screen |
| Scripting Basics | 13 | Shell scripting |
| Better Alternatives | 14 | Modern replacements (fd, ripgrep, bat, etc.) |
| My Answers | 99 | Saved Claude Ask results |

### 8.6 Discovery Catalog

An embedded `catalog.json` file contains 800+ CLI tools with:
- `name`: tool name
- `desc`: one-line description
- `cat`: category name

Loaded at init time via Go's `embed` package. Provides browse-by-category and search functionality without hitting the database.

---

## 9. System Architecture

### 9.1 Module Structure

```
main.go                     Entry point, CLI arg parsing, subcommands
internal/
  claude/
    claude.go               Claude CLI subprocess, system prompt, JSON parsing
  db/
    db.go                   SQLite wrapper, schema, FTS5, CRUD queries
    seed.go                 Starter library data (categories + beginner tools)
  tui/
    app.go                  Bubbletea Model, styles, state machine, messages
    screens.go              Input handling for all screens (Miller, Ask, Discover)
    view.go                 View rendering (Miller columns, Ask, Discover, Help)
    discover.go             Discovery catalog (embedded catalog.json, filtering)
    clipboard.go            Clipboard (pbcopy/wl-copy/xclip) + run-in-terminal
    catalog.json            Embedded tool catalog
```

### 9.2 Bubbletea Architecture

The TUI follows the Elm architecture via Bubbletea:

- **Model** — Single struct holding all application state
- **Update** — `Update(msg)` handles keyboard input and async messages
- **View** — `View()` renders the current state as a string

**Screen routing:**
```
Model.Update(msg)
  |
  +-- screenHome    --> updateHome(msg)     [Miller column navigation]
  +-- screenAsk     --> updateAsk(msg)      [Ask Claude interaction]
  +-- screenDiscover --> updateDiscover(msg) [Discovery catalog browsing]
  +-- showHelp      --> any key closes help overlay
```

**Async messages:**
- `toolsMsg` — Tools loaded for selected category
- `commandsMsg` — Commands loaded for selected tool
- `categoriesMsg` — Categories refreshed (after save)
- `askResultMsg` — Claude response received
- `discoverAddedMsg` — Tool added from discovery
- `statusTickMsg` — Status bar timer tick

### 9.3 Dependencies

| Package | Purpose |
|---|---|
| `charmbracelet/bubbletea` | TUI framework (Elm architecture) |
| `charmbracelet/bubbles` | Text input, spinner components |
| `charmbracelet/lipgloss` | Terminal styling |
| `modernc.org/sqlite` | Pure-Go SQLite (no CGo) |
| `atotto/clipboard` | System clipboard access |

---

## 10. Claude Integration

### 10.1 Architecture

th shells out to the `claude` CLI (Claude Code) as a subprocess:

1. **No API key management** — Claude Code handles auth
2. **No HTTP client** — keeps the binary simple
3. **Zero setup** — if Claude Code is installed, it just works
4. **Graceful fallback** — Ask screen shows "Claude Code not found" message; all browsing works offline

### 10.2 Subprocess Invocation

```go
cmd := exec.CommandContext(ctx, "claude",
    "--print",
    "--output-format", "json",
    "-p", userPrompt,
    "--system-prompt", systemPrompt,
)
```

- `--print` flag: non-interactive, single response
- `--output-format json`: structured output for parsing
- 2-minute timeout via `context.WithTimeout`
- Stdout captured and parsed as JSON

### 10.3 System Prompt

```
You are a CLI documentation assistant for th, a terminal command reference
for people new to the terminal. Respond with ONLY valid JSON.

Rules:
- "name" fields: plain English ("find files by name", not "find -name")
- "command" fields: real, runnable commands with common arguments
- "description": one sentence, under 80 chars, no jargon
- "safety_warning": include for any destructive command (rm, kill, etc.)
- Aim for 5-15 commands per response, grouped by task
```

### 10.4 Response Format

Claude returns JSON matching the `AskResult` struct:

```json
{
  "tool_name": "find-large-files",
  "description": "Ways to find files taking up disk space",
  "answer_commands": [
    {
      "name": "find large files",
      "command": "find / -size +100M -type f",
      "description": "Find all files larger than 100 megabytes"
    }
  ],
  "related_tools": ["du", "ncdu", "fd"]
}
```

### 10.5 Detection

`exec.LookPath("claude")` at startup. The `Asker` interface allows mocking for testing:

```go
type Asker interface {
    Ask(question string) (*db.AskResult, error)
    IsAvailable() bool
}
```

---

## 11. Search Architecture

### 11.1 TUI Search (via FTS5)

Currently used by the CLI `search` command:

```go
// Short queries (1-2 chars): fast prefix match
SELECT id, name, description, category_id, source
FROM tools WHERE name LIKE ? || '%'
ORDER BY access_count DESC, name

// Longer queries (3+ chars): FTS5 with BM25 ranking
SELECT t.id, t.name, t.description, t.category_id, t.source
FROM tools_fts
JOIN tools t ON t.id = tools_fts.rowid
WHERE tools_fts MATCH ? || '*'
ORDER BY rank
```

### 11.2 Discovery Search

The Discover screen uses in-memory filtering on the embedded catalog:

```go
func filterCatalog(query string) []CatalogEntry {
    // Case-insensitive substring match on name and description
}
```

---

## 12. CLI Interface

### 12.1 Commands

```
th                          Launch TUI (browse tools by category)
th ask "question"           Ask Claude about a terminal task
th search <query>           Search across all tools and commands
th export <tool>            Export a tool as JSON to stdout
th doctor                   Check your setup
th --help                   Show help
th --version                Show version
```

### 12.2 Environment Variables

| Variable | Purpose | Default |
|---|---|---|
| `TH_DB` | Path to SQLite database | `~/.config/th/th.db` |
| `XDG_CONFIG_HOME` | Base config directory | `~/.config` |

### 12.3 Exit Behavior

When the user presses `x` on a command in the TUI, th exits and prints the command to stdout. This enables shell integration:

```bash
# Run whatever command the user selected in th
eval "$(th)"
```

---

## 13. Edge Cases & Error Handling

### 13.1 Database

| Scenario | Handling |
|---|---|
| Missing database file | Create with full schema + seed starter library |
| Missing parent directory | `os.MkdirAll` creates it |
| `TH_DB` set | Use that path instead of default |

### 13.2 Claude

| Scenario | Handling |
|---|---|
| Claude not installed | Ask screen shows "Claude Code not found" with install link |
| Claude not installed (CLI) | Prints error to stderr, suggests install URL |
| Claude times out | 2-minute context timeout, returns error |
| Claude returns invalid JSON | Error displayed on Ask screen |

### 13.3 Clipboard

| Platform | Method |
|---|---|
| macOS | `pbcopy` |
| Linux (Wayland) | `wl-copy` |
| Linux (X11) | `xclip -selection clipboard` or `xsel --clipboard --input` |

### 13.4 Run in Terminal

| Platform | Method |
|---|---|
| macOS | AppleScript → Terminal.app `do script` |
| Linux | Tries `gnome-terminal`, `konsole`, `xterm` in order |

---

## 14. Future Roadmap

### v1.1 — Add & Update
- `th add <tool>` — Claude-powered tool addition from CLI
- `th update [tool]` — Staleness detection + Claude refresh
- `th edit <tool>` — Export to temp JSON, open $EDITOR, re-import
- `th delete <tool>` — Remove a tool with confirmation

### v1.2 — Shell Integration
- `eval "$(th shell-init)"` adds a hotkey (Ctrl-H) for overlay mode
- FTS5 search within the TUI (search bar in Miller columns)

### v1.3 — Smart Features
- Usage tracking: surface most-looked-up commands first
- "Did you mean?" suggestions for no-result searches
- Related tools cross-references

### v2.0 — Team & Advanced
- Shared/team libraries via `th sync <url>`
- Direct LLM API calls (opt-in, user-provided API key)
- Natural language search ("how do I undo a git commit?")
- Auto-discovery of tools in `$PATH`
