# terminalHelper — Product Specification

**Version:** 2.0
**Date:** 2026-03-29
**Status:** Final

---

## Table of Contents

1. [Problem Statement](#1-problem-statement)
2. [Product Vision](#2-product-vision)
3. [User Personas](#3-user-personas)
4. [Competitive Analysis](#4-competitive-analysis)
5. [Feature Specification](#5-feature-specification)
6. [Information Architecture](#6-information-architecture)
7. [UX Design](#7-ux-design)
8. [Screen Specifications](#8-screen-specifications)
9. [Data Architecture](#9-data-architecture)
10. [System Architecture](#10-system-architecture)
11. [Claude Integration](#11-claude-integration)
12. [Update System](#12-update-system)
13. [Search Architecture](#13-search-architecture)
14. [Interaction Design](#14-interaction-design)
15. [CLI Interface](#15-cli-interface)
16. [Accessibility & Compatibility](#16-accessibility--compatibility)
17. [Edge Cases & Error Handling](#17-edge-cases--error-handling)
18. [Data Flow Diagrams](#18-data-flow-diagrams)
19. [Implementation Sequence](#19-implementation-sequence)
20. [Future Roadmap](#20-future-roadmap)

---

## 1. Problem Statement

Terminal power users accumulate dozens of CLI tools over time. Each tool has its own flags, subcommands, shortcuts, and conventions. The existing help ecosystem fails users in specific ways:

- **`man` pages** are exhaustive reference docs — terrible for quick lookup.
- **`--help` output** varies wildly in quality and format across tools.
- **`tldr`** provides curated examples but has coverage gaps, no interactivity, and no personalization.
- **`navi`** requires learning a custom cheatsheet format and depends on fzf.
- **`cheat.sh`** requires network connectivity and returns noisy Stack Overflow answers.

**The core pain:** There is no unified, interactive, offline-first tool that lets users maintain a personal command reference library with instant search and a frictionless way to add new tools.

**The deeper problem:** Even when users do build a reference, it goes stale. Tools release new flags, deprecate old ones, and add subcommands. Nobody manually maintains their cheatsheets. The staleness problem is unsolved across all existing tools.

---

## 2. Product Vision

**terminalHelper** is a terminal-native command reference library — a personal, searchable catalog of every CLI tool you use, with all their commands, flags, and shortcuts in one place. It uses Claude to populate and maintain itself automatically.

### Design Principles

1. **Instant** — Sub-frame response times. FTS5-powered search filters as you type. No loading states.
2. **Zero-friction onboarding** — `terminalHelper add ripgrep` and Claude does the rest. No manual data entry.
3. **Self-maintaining** — `terminalHelper update` detects stale entries and refreshes them via Claude. Your library stays current without effort.
4. **Offline-first** — The TUI and all search work without network. Claude is only needed for add/update operations.
5. **Terminal-native** — Feels at home in the terminal. Follows established TUI conventions. Works in tmux/screen.
6. **Composable** — Can be invoked as a quick lookup (search -> copy -> exit) or browsed as a reference.

### Success Metrics

- Time from "I need to look up a command" to having it: < 5 seconds
- Time to add a new tool to the library: < 30 seconds (with Claude)
- Update cycle for entire library: < 5 minutes for 20 tools
- Zero external runtime dependencies (single binary + vendored SQLite)
- Works on any terminal that supports basic ANSI (80x24 minimum)

---

## 3. User Personas

### Primary: The Tool Collector
- Uses 20-50 CLI tools regularly
- Has been burned by forgetting flags for rsync, ffmpeg, awk, etc.
- Maintains scattered notes in Notion/Obsidian/dotfiles
- Wants a single place to search all their tools
- Values speed and keyboard-driven workflow

### Secondary: The Team Lead
- Wants to share CLI knowledge with their team
- Currently maintains a wiki that nobody reads
- Would like to export/share tool configs
- Values standardization across the team

### Tertiary: The Learner
- Recently adopted a new tool (e.g., just started using docker, k8s, git)
- Wants to build muscle memory for common commands
- Benefits from seeing all available commands at a glance
- Values discoverability and clear descriptions

---

## 4. Competitive Analysis

| Feature | terminalHelper | tldr | navi | cheat.sh | man |
|---|---|---|---|---|---|
| Interactive TUI | Yes | No | Yes (fzf) | No | No |
| Offline browsing | Yes | Yes | Yes | No | Yes |
| Custom entries | Yes | PR required | Yes (.cheat) | No | No |
| Search across tools | FTS5 | No | Yes | Yes | No |
| Zero dependencies | Yes | Varies | No (fzf) | No (curl) | Yes |
| Personalized library | Yes | No | Partial | No | No |
| AI-assisted add | Claude auto | N/A | Manual | N/A | N/A |
| Auto-update entries | Yes (Claude) | Community | No | No | Package mgr |
| Structured data | SQLite | Markdown | Custom | Mixed | troff |
| Staleness detection | Yes | No | No | No | No |

**Key differentiators:**
1. **Self-maintaining library** — Claude detects stale entries and updates them automatically
2. **One-command tool addition** — `terminalHelper add <tool>` with zero manual data entry
3. **Real search** — FTS5 with fuzzy matching, cross-tool command search, BM25 ranking
4. **Single binary, zero deps** — Zig + vendored SQLite compiles to a static binary

---

## 5. Feature Specification

### 5.1 Core Features (v1.0)

#### F1: Tool Registry (SQLite)
- SQLite database storing tools and their commands
- FTS5 virtual tables for full-text search across all fields
- Each tool has: name, description, GitHub URL, tags, version hint, timestamps
- Each command has: name, shortcut/flag, description, usage example, category
- Database auto-created on first run with starter tools

#### F2: Interactive List View
- Full-screen TUI showing all registered tools
- FTS5-powered live search filtering as user types
- Shows tool name, description, and command count
- Keyboard navigation with visual selection indicator
- Sorted by access frequency (most used first), then alphabetically
- Claude availability indicator in title bar

#### F3: Tool Detail View
- Shows all commands/flags/shortcuts for a selected tool
- Tabular layout: command name, shortcut, description
- Commands grouped by category with collapsible headers
- Expandable rows showing usage examples
- FTS5 search within the tool's commands
- Copy command to clipboard with a single keypress (`y`/`Y`)

#### F4: Add Tool (Claude-Powered)
- `terminalHelper add <name-or-github-url>` from the CLI
- Shells out to `claude --print` with a research prompt
- Claude investigates the tool (README, man page, --help) and returns structured JSON
- Validates response against schema, shows preview, asks confirmation
- Inserts into SQLite within a transaction
- Falls back to printing the prompt for manual LLM use when Claude isn't available

#### F5: Update System (Claude-Powered)
- `terminalHelper update` checks ALL tools for staleness
- `terminalHelper update <tool>` checks a specific tool
- Staleness detection: compares stored version hash against current `--version` output
- Invokes Claude with current data + fresh `--help` output
- Computes diff: added, removed, changed, unchanged commands
- Shows diff preview before applying
- `--auto` flag applies all changes without confirmation (for scripting/scheduling)

#### F6: Import / Export
- `terminalHelper import <file.json>` — import tool(s) from JSON
- `terminalHelper import -` — import from stdin (pipe-friendly)
- `terminalHelper export <tool>` — export single tool as JSON to stdout
- `terminalHelper export --all` — export entire library
- Validates JSON against schema before importing
- Shows preview and asks confirmation

#### F7: Quick Lookup Mode
- `terminalHelper <toolname>` — jump directly to detail view
- `terminalHelper <toolname> <query>` — detail view, pre-filtered
- Designed for shell hotkey integration

### 5.2 Quality-of-Life Features (v1.0)

#### F8: Starter Library
- Ships with 3 pre-built tools: git, tmux, curl
- Demonstrates the data format without pretending to be comprehensive
- First-run message suggests `terminalHelper update` to expand via Claude

#### F9: Persistent State
- Remember last-viewed tool and scroll position between sessions
- Track access frequency per tool (stored in SQLite `access_count`)
- Sort tools by frequency in list view

#### F10: Clipboard Integration
- Copy individual commands with `y` (yank — vim convention)
- Copy the full usage example with `Y`
- Uses OSC 52 escape sequence (works in most modern terminals including tmux)
- Falls back to `pbcopy` (macOS) / `xclip` (Linux) if OSC 52 unsupported

#### F11: Edit via $EDITOR
- `terminalHelper edit <tool>` exports to temp JSON, opens `$EDITOR`, re-imports on save
- No complex inline editing in the TUI
- Changes validated before applying

#### F12: Non-Interactive CLI Search
- `terminalHelper search <query>` — FTS5 search across all tools and commands
- `terminalHelper search --commands <query>` — search only commands (cross-tool flag search)
- Outputs formatted results to stdout

---

## 6. Information Architecture

```
terminalHelper
|
+-- List View (home)
|   |-- Search bar (always visible, activated by typing or /)
|   |-- Tool list (scrollable, filterable via FTS5)
|   |   |-- Tool entry: name — description (n commands)
|   |   +-- Tool entry: ...
|   +-- Status bar: keybinding hints, tool count, Claude status
|
+-- Detail View (per tool)
|   |-- Header: tool name, description, GitHub URL, last updated
|   |-- Search bar (FTS5 filter within commands)
|   |-- Command table (scrollable, grouped by category)
|   |   |-- Category header (collapsible)
|   |   |-- Command: name | shortcut | description
|   |   |-- (expanded): usage example
|   +-- Status bar: keybinding hints, command count
|
+-- Help Overlay
    |-- TUI keybindings
    +-- CLI command reference
```

### Navigation Model

```
                    Enter on tool
     List View ──────────────────> Detail View
         ^                              |
         |          Esc                 |
         +──────────────────────────────+

     ? from any screen ──> Help Overlay ──> any key closes
```

All navigation is **stack-based**: Esc always goes back one level. The Add flow is entirely CLI-based, not a TUI screen. This keeps the TUI simple: two screens plus a help overlay.

---

## 7. UX Design

### 7.1 Visual Language

**Layout grid:**
- Top row: Screen title + metadata (1 line)
- Separator: horizontal rule (1 line)
- Search bar: input field (1 line)
- Content area: remaining height minus 2 (bottom)
- Separator: horizontal rule (1 line)
- Status bar: keybinding hints (1 line)

**Typography (character-based):**
- Titles: BOLD, default foreground
- Selected item: REVERSE VIDEO (inverted fg/bg)
- Search match highlight: BOLD + YELLOW foreground
- Shortcuts/flags: GREEN foreground
- Descriptions: DIM (faint)
- Errors/warnings: RED foreground
- Success messages: GREEN foreground
- URLs: UNDERLINE + CYAN foreground
- Category headers: BOLD + BLUE foreground

**Box drawing:**
- Use single-line Unicode box characters: `─ │ ┌ ┐ └ ┘ ├ ┤ ┬ ┴ ┼`
- Use `>` as selection indicator (left margin)
- Use `...` for truncated text
- Use `[n/N]` format for scroll position

**Spacing:**
- 1 character left/right padding inside boxes
- 2 character indent for list items
- 1 blank line between sections

### 7.2 Color Palette

Using only base ANSI colors for maximum compatibility:

| Element | Foreground | Background | Style |
|---|---|---|---|
| Screen title | Default | Default | Bold |
| Selected item | Default | Default | Reverse |
| Search input | Default | Default | Underline cursor |
| Match highlight | Yellow | Default | Bold |
| Shortcut/flag | Green | Default | Normal |
| Description | Default | Default | Dim |
| URL | Cyan | Default | Underline |
| Error text | Red | Default | Bold |
| Status bar | Default | Default | Reverse |
| Separator | Default | Default | Dim |
| Category header | Blue | Default | Bold |
| Claude indicator (available) | Green | Default | Normal |
| Claude indicator (unavailable) | Default | Default | Dim |

**Color rules:**
- Respect `NO_COLOR` env var — disable all styling when set
- Detect `TERM=dumb` — fall back to plain text, no escape sequences
- Never use color as the sole differentiator — always pair with text/symbols
- Test renders against: dark bg (default), light bg, Solarized Dark, Solarized Light

### 7.3 Responsive Layout

**Wide terminal (120+ cols):**
```
  terminalHelper                                             [15 tools] [●]
  ──────────────────────────────────────────────────────────────────────────
  Search: [________________________]

    git              Distributed version control system       42 commands
    docker           Container platform                       38 commands
  > tmux             Terminal multiplexer                     27 commands
    ripgrep          Fast recursive search                    18 commands

  ──────────────────────────────────────────────────────────────────────────
  ↑↓ navigate  Enter select  / search  u update  ? help  q quit
```

**Narrow terminal (80 cols):**
```
  terminalHelper                           [15 tools] [●]
  ────────────────────────────────────────────────────────
  Search: [________________________]

    git         Version control              42 cmds
    docker      Container platform           38 cmds
  > tmux        Terminal multiplexer         27 cmds
    ripgrep     Fast recursive search        18 cmds

  ────────────────────────────────────────────────────────
  ↑↓ nav  Enter sel  / search  u upd  q quit
```

**Minimum terminal (60 cols):**
```
  terminalHelper                   [15] [●]
  ──────────────────────────────────────────
  Search: [________________]

    git        Version control...
    docker     Container platf...
  > tmux       Terminal multip...
    ripgrep    Fast recursive ...

  ──────────────────────────────────────────
  ↑↓ Enter / u q
```

**Below 60 cols:** Show warning message suggesting wider terminal.
**Below 24 rows:** Collapse status bar to single line with abbreviated hints.

---

## 8. Screen Specifications

### 8.1 List View (Home Screen)

**Purpose:** Browse and search the tool library. This is the primary interaction surface.

**Layout:**
```
  ┌──────────────────────────────────────────────────────────┐
  │ terminalHelper                          [N tools]    [●] │  <- title + Claude status
  ├──────────────────────────────────────────────────────────┤
  │ Search: [query text|                                 ]   │  <- FTS5 search bar
  ├──────────────────────────────────────────────────────────┤
  │                                                          │
  │   git           Distributed version control       42 cmd │  <- tool list
  │ > docker        Container platform                38 cmd │     (scrollable)
  │   tmux          Terminal multiplexer              27 cmd │
  │   ripgrep       Fast recursive search             18 cmd │
  │   jq            JSON processor                    15 cmd │
  │   curl          Transfer data with URLs           31 cmd │
  │                                                          │
  │                                                    3/15  │  <- scroll position
  │                                                          │
  ├──────────────────────────────────────────────────────────┤
  │ ↑↓ navigate  Enter select  / search  u update  ? help   │  <- keybindings
  └──────────────────────────────────────────────────────────┘
```

**Behavior:**

| Input | Action |
|---|---|
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `Enter` | Open selected tool's detail view |
| `/` | Focus search bar (if not already focused) |
| Any printable char | Append to search query, run FTS5 query |
| `Backspace` | Delete last search char, re-query |
| `Esc` | Clear search if active, else quit |
| `g` | Jump to top of list |
| `G` | Jump to bottom of list |
| `d` | Delete selected tool (with confirmation) |
| `u` | Update selected tool via Claude (shows result in status bar) |
| `?` | Show help overlay |
| `q` / `Ctrl-C` | Quit application |

**Search behavior:**
- Short queries (1-2 chars): SQL LIKE prefix match on tool name for speed
- Longer queries (3+ chars): FTS5 MATCH with auto `*` suffix for prefix matching
- Case-insensitive via FTS5 tokenizer
- Results re-filter on every keystroke (no debounce — SQLite is fast enough)
- Empty query shows all tools sorted by access frequency
- Matching characters highlighted in yellow bold
- If no results: show "No tools match '{query}'" with hint to add via CLI

**Claude status indicator:**
- `[●]` (green) = `claude` CLI found in `$PATH`
- `[○]` (dim) = `claude` CLI not found
- Purely informational, shown in title row

**Sort order (empty search):**
1. By `access_count` descending (most used first)
2. Alphabetical within same count

**Sort order (active search):**
1. BM25 relevance score from FTS5

**Empty state (no tools registered):**
```
  terminalHelper

  Your library is empty.

  Get started:
    terminalHelper add <tool>       Add a tool via Claude
    terminalHelper import <file>    Import from JSON
    terminalHelper init-starter     Load starter tools (git, tmux, curl)

  ? help  q quit
```

### 8.2 Detail View

**Purpose:** View all commands, flags, and shortcuts for a specific tool.

**Layout:**
```
  ┌──────────────────────────────────────────────────────────┐
  │ tmux — Terminal multiplexer                   Updated 3d │  <- tool header
  │ https://github.com/tmux/tmux                             │  <- github url
  ├──────────────────────────────────────────────────────────┤
  │ Search: [                                            ]   │  <- command search
  ├──────────────────────────────────────────────────────────┤
  │ Command              Shortcut      Description           │  <- column headers
  │ ─────────────────────────────────────────────────────    │
  │                                                          │
  │ Windows                                                  │  <- category header
  │   new window         Ctrl-b c      Create new window     │  <- command rows
  │ > split horizontal   Ctrl-b "      Split pane horiz.     │     (scrollable)
  │   split vertical     Ctrl-b %      Split pane vert.      │
  │                                                          │
  │ Navigation                                               │  <- category header
  │   next window        Ctrl-b n      Switch to next win    │
  │   previous window    Ctrl-b p      Switch to prev win    │
  │                                                    2/31  │
  ├──────────────────────────────────────────────────────────┤
  │ Usage: tmux split-window -h                              │  <- usage for selected
  ├──────────────────────────────────────────────────────────┤
  │ ↑↓ navigate  y copy cmd  Y copy usage  / search  Esc bk │  <- keybindings
  └──────────────────────────────────────────────────────────┘
```

**Behavior:**

| Input | Action |
|---|---|
| `↑` / `k` | Move selection up |
| `↓` / `j` | Move selection down |
| `Enter` | Toggle expanded view (full usage + notes) |
| `/` | Focus command search bar |
| `y` | Copy selected command's shortcut to clipboard |
| `Y` | Copy selected command's usage example to clipboard |
| `Esc` | If search active: clear. If expanded: collapse. Else: back to list |
| `g` / `G` | Jump to top / bottom |
| `?` | Show help overlay |

**Column layout:**
- Name: 25% of width (min 15 chars)
- Shortcut: 20% of width (min 12 chars)
- Description: remaining space
- If terminal too narrow (< 80 cols): hide description, show in usage bar

**Category grouping:**
- When commands have the `category` field, group under bold blue headers
- Press `Enter` on a category header to collapse/expand that group
- When searching, categories are flattened — results shown flat ranked by FTS5

**Expanded row:**
```
  > split horizontal   Ctrl-b "      Split pane horizontally
    ├─ Usage:  tmux split-window -h
    └─ Splits the current pane into two side by side.
```

**Copy feedback:**
- Status bar briefly shows: `Copied: Ctrl-b "` (for 2 seconds)
- Then reverts to normal keybinding hints

**"Updated 3d" timestamp:**
- Shows time since `tools.updated_at`
- Format: `Updated Nd` (days), `Updated Nw` (weeks), `Updated Nm` (months), `Never updated`

### 8.3 Help Overlay

Triggered by `?` from any screen. Draws on top of current content.

```
  ┌─────────── terminalHelper Help ────────────────┐
  │                                                 │
  │  TUI Navigation                                 │
  │    ↑/k ↓/j    Move up/down                      │
  │    g/G         Jump to top/bottom                │
  │    Enter       Select / expand / collapse        │
  │    Esc         Back / close / clear              │
  │    /           Search (FTS5 full-text)            │
  │                                                 │
  │  Actions                                        │
  │    d           Delete tool (from list view)      │
  │    u           Update tool via Claude            │
  │    y           Copy shortcut to clipboard        │
  │    Y           Copy usage to clipboard           │
  │                                                 │
  │  CLI Commands                                   │
  │    add <tool>        Add a tool via Claude       │
  │    update [tool]     Check for stale entries     │
  │    edit <tool>       Edit in $EDITOR             │
  │    import <file>     Import from JSON            │
  │    export <tool>     Export as JSON              │
  │    search <query>    Search across all tools     │
  │                                                 │
  │  General                                        │
  │    ?           Toggle this help                  │
  │    q           Quit                              │
  │    Ctrl-C      Force quit                        │
  │                                                 │
  │           Press any key to close                 │
  └─────────────────────────────────────────────────┘
```

---

## 9. Data Architecture

### 9.1 SQLite Schema

```sql
-- Schema version tracking
CREATE TABLE schema_version (
    version INTEGER NOT NULL,
    applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);

INSERT INTO schema_version (version) VALUES (1);

-- Tools table
CREATE TABLE tools (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE,
    description TEXT NOT NULL DEFAULT '',
    github_url TEXT DEFAULT '',
    tags TEXT DEFAULT '[]',            -- JSON array stored as text
    added_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    access_count INTEGER NOT NULL DEFAULT 0,
    version_hint TEXT DEFAULT NULL,    -- hash of last-known --version output
    last_checked_at TEXT DEFAULT NULL  -- when staleness was last checked
);

-- Commands table
CREATE TABLE commands (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tool_id INTEGER NOT NULL REFERENCES tools(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    shortcut TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    usage TEXT NOT NULL DEFAULT '',
    category TEXT DEFAULT NULL,
    UNIQUE(tool_id, name, shortcut)
);

-- Indexes
CREATE INDEX idx_tools_name ON tools(name);
CREATE INDEX idx_tools_access_count ON tools(access_count DESC);
CREATE INDEX idx_commands_tool_id ON commands(tool_id);
CREATE INDEX idx_commands_category ON commands(category);

-- App state (key-value store)
CREATE TABLE app_state (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

INSERT INTO app_state (key, value) VALUES ('last_viewed_tool', '');
INSERT INTO app_state (key, value) VALUES ('last_scroll_position', '0');
```

### 9.2 FTS5 Virtual Tables

```sql
-- Full-text search across tools
CREATE VIRTUAL TABLE tools_fts USING fts5(
    name,
    description,
    tags,
    content='tools',
    content_rowid='id',
    tokenize='porter unicode61'
);

-- Full-text search across commands
CREATE VIRTUAL TABLE commands_fts USING fts5(
    name,
    shortcut,
    description,
    usage,
    content='commands',
    content_rowid='id',
    tokenize='porter unicode61'
);

-- Triggers to keep FTS indexes synchronized
CREATE TRIGGER tools_ai AFTER INSERT ON tools BEGIN
    INSERT INTO tools_fts(rowid, name, description, tags)
    VALUES (new.id, new.name, new.description, new.tags);
END;

CREATE TRIGGER tools_ad AFTER DELETE ON tools BEGIN
    INSERT INTO tools_fts(tools_fts, rowid, name, description, tags)
    VALUES ('delete', old.id, old.name, old.description, old.tags);
END;

CREATE TRIGGER tools_au AFTER UPDATE ON tools BEGIN
    INSERT INTO tools_fts(tools_fts, rowid, name, description, tags)
    VALUES ('delete', old.id, old.name, old.description, old.tags);
    INSERT INTO tools_fts(rowid, name, description, tags)
    VALUES (new.id, new.name, new.description, new.tags);
END;

CREATE TRIGGER commands_ai AFTER INSERT ON commands BEGIN
    INSERT INTO commands_fts(rowid, name, shortcut, description, usage)
    VALUES (new.id, new.name, new.shortcut, new.description, new.usage);
END;

CREATE TRIGGER commands_ad AFTER DELETE ON commands BEGIN
    INSERT INTO commands_fts(commands_fts, rowid, name, shortcut, description, usage)
    VALUES ('delete', old.id, old.name, old.shortcut, old.description, old.usage);
END;

CREATE TRIGGER commands_au AFTER UPDATE ON commands BEGIN
    INSERT INTO commands_fts(commands_fts, rowid, name, shortcut, description, usage)
    VALUES ('delete', old.id, old.name, old.shortcut, old.description, old.usage);
    INSERT INTO commands_fts(rowid, name, shortcut, description, usage)
    VALUES (new.id, new.name, new.shortcut, new.description, new.usage);
END;
```

### 9.3 Zig Type Definitions

```zig
const Command = struct {
    id: i64,
    tool_id: i64,
    name: []const u8,
    shortcut: []const u8,
    description: []const u8,
    usage: []const u8,
    category: ?[]const u8,
};

const Tool = struct {
    id: i64,
    name: []const u8,
    description: []const u8,
    github_url: []const u8,
    tags: []const u8,          // JSON array as string
    added_at: []const u8,
    updated_at: []const u8,
    access_count: u32,
    version_hint: ?[]const u8,
    last_checked_at: ?[]const u8,
    commands: ?[]Command,      // populated when loading detail view
};
```

### 9.4 Storage Details

- **Default path:** `~/.config/terminalHelper/terminalHelper.db`
- **Override:** `--db-path <path>` CLI flag, or `TERMINALHELPER_DB` env var
- **Concurrency:** SQLite handles concurrent access natively. No lock files needed.
- **Max expected size:** ~2MB for 100 tools with 30 commands each
- **WAL mode:** Enabled for better read concurrency
- **Migrations:** Schema version table tracks applied migrations. Each migration is a comptime string in `db.zig`.

### 9.5 Starter Library

Compiled into the binary as Zig comptime data. On first run (database doesn't exist):

1. Create database with full schema
2. Insert 3 starter tools: **git**, **tmux**, **curl**
3. Print welcome message suggesting `terminalHelper update` to expand via Claude

The starter entries are intentionally brief (~15 commands each) to demonstrate the format. Running `terminalHelper update` on them will expand to 30-50+ commands each.

---

## 10. System Architecture

### 10.1 Module Structure

```
src/
  main.zig            Entry point, CLI arg parsing, dispatches to TUI or CLI commands
  app.zig             TUI application state machine, screen routing, main loop
  terminal.zig        Raw mode, ANSI escape codes, input parsing, output buffering, clipboard
  ui.zig              Drawing primitives (boxes, text, colors, lists, tables)
  db.zig              SQLite wrapper, schema DDL, migrations, all queries
  claude.zig          Claude CLI subprocess integration, prompt templates, response parsing
  json.zig            JSON import/export, validation, schema definitions
  screens/
    list.zig          Home screen — tool browser with FTS5 search
    detail.zig        Tool detail — command table with search/copy
    help.zig          Help overlay
  starter.zig         Compiled-in starter data (git, tmux, curl)
```

### 10.2 Module Dependency Graph

```
main.zig
  |
  +-- [CLI mode] --> db.zig, claude.zig, json.zig, starter.zig
  |
  +-- [TUI mode] --> app.zig
                       |
                       +-> screens/list.zig    -> ui.zig, db.zig
                       +-> screens/detail.zig  -> ui.zig, db.zig, terminal.zig (clipboard)
                       +-> screens/help.zig    -> ui.zig
                       +-> terminal.zig

db.zig           -> (sqlite3 via @cImport) — no project deps
terminal.zig     -> (std.posix, ANSI) — no project deps
ui.zig           -> terminal.zig
json.zig         -> (std.json) — no project deps
claude.zig       -> json.zig (for parsing responses)
starter.zig      -> db.zig (for inserting starter data)
```

No circular dependencies. `db.zig`, `terminal.zig`, and `json.zig` are leaf modules.

### 10.3 Build System

**Vendored SQLite:**
```
vendor/
  sqlite3/
    sqlite3.c          SQLite amalgamation (~250KB compressed)
    sqlite3.h
```

**build.zig:**
```zig
const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});

    // Build SQLite as a static C library
    const sqlite_lib = b.addStaticLibrary(.{
        .name = "sqlite3",
        .target = target,
        .optimize = optimize,
    });

    sqlite_lib.addCSourceFile(.{
        .file = b.path("vendor/sqlite3/sqlite3.c"),
        .flags = &.{
            "-DSQLITE_DQS=0",                    // Disallow double-quoted strings
            "-DSQLITE_THREADSAFE=0",              // Single-threaded
            "-DSQLITE_DEFAULT_MEMSTATUS=0",       // Disable memory status tracking
            "-DSQLITE_DEFAULT_WAL_SYNCHRONOUS=1", // Normal sync in WAL mode
            "-DSQLITE_LIKE_DOESNT_MATCH_BLOBS",   // Optimization
            "-DSQLITE_OMIT_DEPRECATED",           // Remove deprecated APIs
            "-DSQLITE_OMIT_SHARED_CACHE",         // Not needed
            "-DSQLITE_USE_ALLOCA",                // Use alloca for temp allocations
            "-DSQLITE_ENABLE_FTS5",               // Full-text search
        },
    });
    sqlite_lib.linkLibC();

    // Main executable
    const exe = b.addExecutable(.{
        .name = "terminalHelper",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
        }),
    });

    exe.linkLibrary(sqlite_lib);
    exe.root_module.addIncludePath(b.path("vendor/sqlite3"));
    exe.linkLibC();

    b.installArtifact(exe);

    // Run step
    const run_cmd = b.addRunArtifact(exe);
    run_cmd.step.dependOn(b.getInstallStep());
    if (b.args) |args| run_cmd.addArgs(args);
    const run_step = b.step("run", "Run terminalHelper");
    run_step.dependOn(&run_cmd.step);

    // Test step
    const tests = b.addTest(.{
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
        }),
    });
    tests.linkLibrary(sqlite_lib);
    tests.root_module.addIncludePath(b.path("vendor/sqlite3"));
    tests.linkLibC();

    const test_step = b.step("test", "Run unit tests");
    test_step.dependOn(&b.addRunArtifact(tests).step);
}
```

### 10.4 SQLite Zig Wrapper

Access SQLite via `@cImport` in `db.zig`:

```zig
const c = @cImport({
    @cInclude("sqlite3.h");
});
```

The wrapper provides:
- `Db.open(path)` / `Db.close()`
- `Db.exec(sql)` — for DDL and simple statements
- `Db.prepare(sql)` -> `Statement` — for parameterized queries
- `Statement.bind(...)` / `Statement.step()` / `Statement.column(...)`
- `Statement.finalize()`
- Error handling that converts SQLite error codes to Zig errors

`db.zig` is the **only** file that imports `sqlite3.h`. All other modules interact with the database through functions exported by `db.zig`.

### 10.5 Main Loop Architecture

```
┌──────────────────────────────────────────────┐
│                 Main Loop                     │
│                                               │
│  1. Read input event (non-blocking, 100ms)    │
│  2. Dispatch to active screen's handleInput() │
│  3. Process screen transitions                │
│  4. Call active screen's draw()               │
│  5. Flush output buffer to terminal           │
│  6. Loop until should_quit                    │
│                                               │
└──────────────────────────────────────────────┘
```

- **Event-driven:** Blocks on input read with 100ms timeout. CPU at idle: ~0%.
- **Buffered output:** All writes go to `ArrayList(u8)`, flushed once per frame.
- **Synchronized output:** `\x1b[?2026h` / `\x1b[?2026l` to eliminate flicker.
- **Alternate screen:** `\x1b[?1049h` preserves user's terminal content.
- **Raw mode:** Disable echo, canonical mode, signals. Handle Ctrl-C in input loop.

---

## 11. Claude Integration

### 11.1 Architecture

terminalHelper shells out to the `claude` CLI (Claude Code) as a subprocess for add and update operations. This is the preferred approach because:

1. **No API key management** — Claude Code handles auth
2. **No HTTP client** — keeps the binary simple
3. **Claude Code can use tools** — web search, file reading, far more capable than raw API
4. **Zero setup** — if Claude Code is installed, it just works
5. **Graceful fallback** — prints the prompt for manual use when Claude isn't available

### 11.2 Subprocess Invocation

```zig
// In claude.zig
pub fn invokeClaude(
    allocator: Allocator,
    system_prompt: []const u8,
    user_prompt: []const u8,
) !ClaudeResult {
    const claude_path = findClaudeCli(allocator) orelse return error.ClaudeNotFound;

    var child = std.process.Child.init(.{
        .argv = &.{
            claude_path,
            "--print",
            "--output-format", "json",
            "--system-prompt", system_prompt,
            user_prompt,
        },
        .allocator = allocator,
        .stdout_behavior = .pipe,
        .stderr_behavior = .pipe,
    });

    try child.spawn();
    const stdout = try child.stdout.?.reader().readAllAlloc(allocator, 1024 * 1024);
    const result = try child.wait();

    if (result.term.exited != 0) return error.ClaudeFailed;

    return .{ .tool_json = extractContent(allocator, stdout), .success = true };
}
```

Key details:
- `--print` flag: non-interactive, single response
- `--output-format json`: structured output for reliable parsing
- Timeout: 60 seconds to avoid hanging
- 1MB stdout limit (typical responses are 5-20KB)
- Stderr captured separately for error reporting

### 11.3 Prompt Templates

**System prompt (shared across add/update):**

```
You are a CLI documentation assistant for terminalHelper, a terminal command
reference library.

You MUST respond with ONLY valid JSON matching the exact schema provided.
No markdown fences, no explanatory text, no commentary. Just the JSON object.

Rules for the data:
- "name" fields should be human-readable (e.g., "recursive search", "new window")
- "shortcut" should be the flag or keybinding itself (e.g., "-r", "--verbose", "Ctrl-b c")
- "usage" must be a real, runnable example command — not pseudocode
- "description" should be concise, under 80 characters
- "tags" should be lowercase, hyphenated (e.g., "version-control", "file-search")
- Aim for completeness: include ALL subcommands, commonly used flags, and keyboard shortcuts
- Typical tool should have 20-50 command entries
```

**User prompt for `add`:**

```
Document the CLI tool: {name}
{if github_url: "Repository: {github_url}"}

Research this tool thoroughly. Include all subcommands, commonly used flags,
keyboard shortcuts (if interactive), and important options.

Respond with this exact JSON structure:
{
  "name": "{name}",
  "description": "<one-line description>",
  "github_url": "<github url or empty string>",
  "tags": ["<category>", ...],
  "commands": [
    {
      "name": "<command or feature name>",
      "shortcut": "<flag, keybinding, or alias>",
      "description": "<what it does>",
      "usage": "<real example invocation>",
      "category": "<grouping like 'navigation', 'editing', etc. or null>"
    }
  ]
}
```

**User prompt for `update`:**

```
I have an existing command reference for the tool: {name}
{if github_url: "Repository: {github_url}"}

Here is the current data (which may be outdated or incomplete):

{current_tool_json}

{if help_output: "Here is the tool's current --help output:\n{help_output}"}
{if version_output: "Current version: {version_output}"}

Please review and update this reference:
1. Add any commands/flags that are missing
2. Update descriptions or usage examples that are outdated
3. Remove commands that no longer exist in the tool
4. Keep commands that are still accurate unchanged

Respond with the complete updated JSON in the same schema as above.
Include ALL commands (both existing accurate ones and new/updated ones).
```

### 11.4 Fallback Behavior

When `claude` CLI is not found in `$PATH`:

```
$ terminalHelper add ripgrep

Claude CLI not found in $PATH. Falling back to manual mode.

Copy the following prompt and send it to any LLM, then import the
result with: terminalHelper import <file.json>

--- PROMPT START ---
[full prompt printed to stdout]
--- PROMPT END ---

Tip: Install Claude Code (https://docs.anthropic.com/en/docs/claude-code)
to enable automatic tool addition.
```

### 11.5 Response Validation

When parsing Claude's JSON response (`json.zig`):

1. Parse JSON via `std.json.parseFromSlice`
2. Validate required fields present and non-empty (`name`, `description`)
3. Validate `name` is reasonable (no control chars, < 64 chars)
4. Validate URL format if `github_url` is non-empty
5. Warn if fewer than 5 commands (possible incomplete response)
6. Warn if any field exceeds 500 chars
7. Return parsed struct or detailed error message

---

## 12. Update System

The update system is the core differentiating feature. It keeps the tool library current without manual effort.

### 12.1 Staleness Detection

"Checking" a tool means:

1. **Version check:** Run `{tool_name} --version` (fallback: `-V`, `-v`, `version`)
   - Hash the output, compare against `version_hint` in the `tools` table
   - If hash differs: tool has been updated, mark as "potentially stale"
   - If hash matches: tool hasn't changed, skip unless `--force`
   - If tool not in `$PATH`: skip (tool may not be installed, not an error)

2. **Time-based check:** Compare `last_checked_at` against current time
   - Default threshold: 30 days
   - If never checked (`NULL`): always check
   - `--force` ignores the time threshold

3. **Completeness heuristic:** Tool with fewer than 10 commands is likely incomplete — recheck even if version unchanged

### 12.2 Update Flow

```
$ terminalHelper update tmux

Checking tmux... stale (version changed: tmux 3.3a -> tmux 3.4)
Fetching updated documentation via Claude...

Updating tmux (27 commands -> 31 commands)

  + resize pane up      Ctrl-b Alt-Up    Resize pane upward           [NEW]
  + resize pane down    Ctrl-b Alt-Down  Resize pane downward         [NEW]
  + popup window        Ctrl-b P         Open popup window            [NEW]
  + run shell command   Ctrl-b :         Enter command prompt         [NEW]
  ~ split horizontal    Ctrl-b "         Split pane horizontally      [UPDATED]
  - detach other        Ctrl-b D         Detach other clients         [REMOVED]

  Summary: +4 new, ~1 updated, -1 removed, 26 unchanged

  Apply changes? [y/N] y

Updated tmux: 4 added, 1 updated, 1 removed.
```

### 12.3 Batch Update

```
$ terminalHelper update

Checking 15 tools for updates...

  git          checking... up to date (checked 2 days ago)
  tmux         checking... UPDATE AVAILABLE (4 new, 1 removed)
  curl         checking... up to date
  ripgrep      checking... not installed (skipped)
  docker       checking... UPDATE AVAILABLE (7 new, 2 updated)
  ...

2 tools have updates. Review changes? [y/N]
```

Then shows diffs one at a time. With `--auto`, applies all without prompting.

### 12.4 Diff Computation

```zig
const DiffEntry = struct {
    status: enum { added, removed, changed, unchanged },
    command_name: []const u8,
    shortcut: []const u8,
    old_description: ?[]const u8,
    new_description: ?[]const u8,
};

fn computeDiff(current: []Command, proposed: []Command) []DiffEntry {
    // Match by (name, shortcut) pair as identity key
    // name+shortcut match but description/usage differ: CHANGED
    // In proposed but not current: ADDED
    // In current but not proposed: REMOVED
    // Otherwise: UNCHANGED
}
```

### 12.5 Update from TUI

Pressing `u` on a selected tool in the list view:
1. Temporarily exits alternate screen (shows normal terminal)
2. Runs the update flow with interactive confirmation
3. Re-enters alternate screen with refreshed data
4. Status bar shows "Updated tmux: 4 added, 1 updated, 1 removed." for 5 seconds

### 12.6 Getting Tool Info

```zig
fn getToolHelp(allocator: Allocator, tool_name: []const u8) ?[]const u8 {
    // Try in order: --help, -h, help
    // Capture first 8KB of stdout (truncate to avoid overloading Claude prompt)
    // Return null if tool not found in $PATH
    // Timeout: 5 seconds
}

fn getToolVersion(allocator: Allocator, tool_name: []const u8) ?[]const u8 {
    // Try in order: --version, -V, -v, version
    // Return first line of output
    // Return null if tool not found
}
```

---

## 13. Search Architecture

### 13.1 FTS5 Configuration

The `porter unicode61` tokenizer provides:
- **Porter stemming:** "searching" matches "search", "recursive" matches "recurse"
- **Unicode normalization:** Handles accented characters
- **Case-insensitive:** Built into the tokenizer

### 13.2 TUI Search (List View)

```sql
-- Short queries (1-2 chars): fast prefix match
SELECT t.id, t.name, t.description, COUNT(c.id) as cmd_count
FROM tools t
LEFT JOIN commands c ON c.tool_id = t.id
WHERE t.name LIKE ?1 || '%'
GROUP BY t.id
ORDER BY t.access_count DESC, t.name ASC;

-- Longer queries (3+ chars): FTS5 with BM25 ranking
SELECT t.id, t.name, t.description, COUNT(c.id) as cmd_count, rank
FROM tools_fts
JOIN tools t ON t.id = tools_fts.rowid
LEFT JOIN commands c ON c.tool_id = t.id
WHERE tools_fts MATCH ?1 || '*'
GROUP BY t.id
ORDER BY rank;
```

### 13.3 TUI Search (Detail View)

```sql
-- FTS5 search within a tool's commands
SELECT c.id, c.name, c.shortcut, c.description, c.usage, c.category
FROM commands_fts
JOIN commands c ON c.id = commands_fts.rowid
WHERE commands_fts MATCH ?1 || '*'
  AND c.tool_id = ?2
ORDER BY rank;
```

### 13.4 CLI Cross-Tool Command Search

```
$ terminalHelper search --commands "--recursive"

  find      recursive search       -R               Recursively search dirs
  grep      recursive              -r, --recursive  Search recursively
  ripgrep   (default behavior)     (none)           Recursive by default
  chmod     recursive              -R               Change perms recursively
```

```sql
SELECT t.name, c.name, c.shortcut, c.description
FROM commands_fts
JOIN commands c ON c.id = commands_fts.rowid
JOIN tools t ON t.id = c.tool_id
WHERE commands_fts MATCH '"--recursive"'
ORDER BY t.name, rank;
```

### 13.5 FTS5 Query Syntax

The TUI search bar auto-appends `*` for prefix matching as the user types. The CLI `search` command passes queries as-is, giving power users full FTS5 syntax:

- **Prefix matching:** `git*` matches "git", "github"
- **Phrase matching:** `"new window"` matches the exact phrase
- **Boolean AND:** `split pane` (implicit AND)
- **Boolean OR:** `split OR merge`
- **Negation:** `split NOT vertical`
- **Column filtering:** `name:split` (search only the name column)

---

## 14. Interaction Design

### 14.1 Input Handling

```zig
const InputEvent = union(enum) {
    char: u21,       // Unicode codepoint
    enter,
    escape,
    backspace,
    delete,
    tab,
    arrow_up,
    arrow_down,
    arrow_left,
    arrow_right,
    home,
    end,
    page_up,
    page_down,
    ctrl_c,
    ctrl_d,
    resize,
    none,            // timeout, no input
};
```

**Escape sequence parsing:**
- `\x1b[A` -> arrow_up, `\x1b[B` -> arrow_down, etc.
- `\x1b[H` -> home, `\x1b[F` -> end
- `\x1b[5~` -> page_up, `\x1b[6~` -> page_down
- Bare `\x1b` with no follow-up within 50ms -> escape key
- Handle both xterm and vt100 variants

### 14.2 Scroll Behavior

- List scrolls to keep selection visible with 3-line padding from edges
- Page up/down moves by `visible_height - 3` lines (overlap for context)
- `g`/`G` jump to first/last item
- Scroll position indicator: `[3/27]` in bottom-right of content area
- If list fits on screen: no scroll indicator shown

### 14.3 State Transitions

```zig
fn handleInput(app: *App, event: InputEvent) void {
    switch (app.screen) {
        .list => {
            switch (app.list.handleInput(event)) {
                .open_tool => |idx| {
                    app.screen = .detail;
                    app.detail.init(app.db, idx);
                },
                .quit => app.should_quit = true,
                .none => {},
            }
        },
        .detail => {
            switch (app.detail.handleInput(event)) {
                .back => app.screen = .list,
                .quit => app.should_quit = true,
                .none => {},
            }
        },
    }
}
```

---

## 15. CLI Interface

### 15.1 Full Command Set

```
terminalHelper                           # Launch TUI (browse + search)
terminalHelper <tool>                    # TUI: jump to detail view for <tool>
terminalHelper <tool> <query>            # TUI: detail view, pre-filtered

terminalHelper add <name-or-github-url>  # Add a tool via Claude
terminalHelper add --manual              # Print prompt to stdout for manual LLM use

terminalHelper update                    # Check ALL tools for staleness, update via Claude
terminalHelper update <tool>             # Check and update a specific tool
terminalHelper update --auto             # Update all without confirmation
terminalHelper update --force            # Ignore staleness threshold, re-check everything

terminalHelper edit <tool>               # Export to temp JSON, open $EDITOR, re-import

terminalHelper delete <tool>             # Delete a tool (with confirmation)

terminalHelper import <file.json>        # Import tool(s) from JSON file
terminalHelper import -                  # Import from stdin

terminalHelper export <tool>             # Export single tool as JSON to stdout
terminalHelper export --all              # Export entire library as JSON

terminalHelper search <query>            # FTS5 search across all tools and commands
terminalHelper search --commands <query> # Search only commands (cross-tool)

terminalHelper list                      # List all tools (name + description)
terminalHelper list --json               # List all tools as JSON array

terminalHelper migrate                   # Import from v1 JSON file

terminalHelper --db-path <path>          # Use custom database path
terminalHelper --version                 # Show version
terminalHelper --help                    # Show help
```

### 15.2 Environment Variables

| Variable | Purpose | Default |
|---|---|---|
| `TERMINALHELPER_DB` | Path to SQLite database | `~/.config/terminalHelper/terminalHelper.db` |
| `TERMINALHELPER_CLAUDE` | Path to `claude` CLI | Searches `$PATH` |
| `EDITOR` | Editor for `edit` command | Falls back to `vi` |
| `NO_COLOR` | Disable all color output | unset |
| `TERM` | Terminal type detection | from environment |

### 15.3 File Locations

| File | Purpose |
|---|---|
| `~/.config/terminalHelper/terminalHelper.db` | SQLite database |
| `~/.config/terminalHelper/tools.json` | Legacy v1 file (read by `migrate`, never written) |

No `.bak`, `.tmp`, or `.lock` files. SQLite provides ACID transactions natively.

---

## 16. Accessibility & Compatibility

### 16.1 Terminal Compatibility

| Terminal | Status | Notes |
|---|---|---|
| iTerm2 | Full support | OSC 52 clipboard, true color |
| Terminal.app | Full support | pbcopy fallback for clipboard |
| Alacritty | Full support | OSC 52 clipboard |
| Kitty | Full support | OSC 52 clipboard |
| GNOME Terminal | Full support | OSC 52 may need enabling |
| Windows Terminal | Full support | clip.exe for clipboard |
| tmux | Full support | OSC 52 passthrough, alternate screen |
| screen | Partial | Some escape sequence issues |
| SSH sessions | Full support | OSC 52 works if terminal supports it |
| TERM=dumb | Degraded | Plain text output, no interactivity |

### 16.2 Accessibility Features

- **No color-only indicators:** Every colored element has a text/symbol equivalent
- **Screen reader friendly:** Text-based content with logical reading order
- **Keyboard-only:** All features accessible via keyboard
- **`NO_COLOR` support:** Respects the no-color.org standard
- **High contrast mode:** Reverse video selection works on any theme
- **No animation/blinking:** Static UI, no distracting motion
- **Consistent keybindings:** Same keys do the same thing on every screen

### 16.3 Character Encoding

- Input/output: UTF-8 (Zig's native string encoding)
- Box-drawing: Unicode (U+2500 block) — safe on all modern terminals
- Fallback for `TERM=dumb`: ASCII characters (`-`, `|`, `+`)

---

## 17. Edge Cases & Error Handling

### 17.1 Terminal Edge Cases

| Scenario | Handling |
|---|---|
| Terminal < 60 cols | Warning message, suggest resizing |
| Terminal < 10 rows | Minimal mode: search + list only, no chrome |
| Terminal resize | Catch SIGWINCH, reflow layout, redraw |
| Not a TTY (piped input) | Detect with `isatty()`, run in non-interactive mode |
| Broken pipe | Catch SIGPIPE, exit cleanly |
| Ctrl-C during raw mode | Handle in input loop, restore terminal, exit |
| Crash/panic during raw mode | `defer terminal.deinit()` ensures cleanup |

### 17.2 Data Edge Cases

| Scenario | Handling |
|---|---|
| Missing database file | Create with full schema + starter library |
| Corrupted database | SQLite `PRAGMA integrity_check`; offer to reset |
| Permission denied | Clear error with path and required permissions |
| Disk full on write | Transaction fails, database unchanged, show error |
| Tool with 0 commands | Allowed — show empty state in detail view |
| Tool with 500+ commands | Only render visible rows (virtual scrolling) |
| Duplicate tool on import | Prompt: merge, replace, or rename |

### 17.3 Claude Edge Cases

| Scenario | Handling |
|---|---|
| Claude not installed | Print prompt to stdout with manual instructions |
| Claude times out (> 60s) | Kill subprocess, show error, suggest `--manual` |
| Claude returns invalid JSON | Show parse error, offer to retry or use `--manual` |
| Claude returns incomplete data | Warn if < 5 commands, ask to proceed or retry |
| Claude returns wrong tool | Validate `name` field matches request, warn if mismatch |
| Network unavailable | Claude CLI handles this; we surface its error message |

### 17.4 Input Edge Cases

| Scenario | Handling |
|---|---|
| Paste multi-line into search | Take first line only |
| Very long search query | Fixed buffer (256 chars), stop at limit |
| Non-ASCII input | UTF-8 supported, FTS5 handles via unicode61 tokenizer |
| Rapid key repeat | Batch all buffered input before redrawing |
| Escape sequence fragments | 50ms timeout for disambiguation |

---

## 18. Data Flow Diagrams

### 18.1 Add Flow

```
terminalHelper add ripgrep
        |
        v
  [1. Check for `claude` in $PATH]
        |
  Found? --No--> Print prompt to stdout, exit
        |
       Yes
        v
  [2. Build system + user prompts]
        v
  [3. Spawn `claude --print` subprocess]
        v
  [4. Read stdout, parse JSON]
        |
  Valid? --No--> Show error, suggest --manual
        |
       Yes
        v
  [5. Print preview: name, desc, N commands]
  [6. Ask y/N confirmation]
        |
       Yes
        v
  [7. BEGIN TRANSACTION]
  [8. INSERT tool]
  [9. INSERT commands (FTS auto-syncs via triggers)]
  [10. COMMIT]
        v
  "Added ripgrep with 34 commands."
```

### 18.2 Update Flow

```
terminalHelper update tmux
        |
        v
  [1. SELECT tool + commands from SQLite]
        v
  [2. Run `tmux --version`, hash output]
  [3. Compare hash to tools.version_hint]
        |
  Stale? --No--> "tmux is up to date." exit
        |
       Yes (or --force)
        v
  [4. Run `tmux --help`, capture output]
  [5. Build update prompt with current data + help output]
  [6. Spawn `claude --print`]
  [7. Parse response]
        v
  [8. computeDiff(current_commands, proposed_commands)]
        v
  [9. Display diff: +N new, ~N updated, -N removed]
  [10. Ask y/N (unless --auto)]
        |
       Yes
        v
  [11. BEGIN TRANSACTION]
  [12. DELETE removed commands]
  [13. UPDATE changed commands]
  [14. INSERT new commands]
  [15. UPDATE tools SET version_hint, last_checked_at, updated_at]
  [16. COMMIT]
        v
  "Updated tmux: 4 added, 1 updated, 1 removed."
```

### 18.3 TUI Search Flow

```
User types "rec" in list view
        |
        v
  [1. Query length check]
        |
  < 3 chars --> LIKE prefix match on tools.name
  >= 3 chars --> FTS5 MATCH 'rec*' on tools_fts
        |
        v
  [2. Execute query, get results with cmd counts]
        v
  [3. Update displayed list, reset scroll to top]
  [4. Highlight matching text]
        v
  [5. Render to output buffer, flush to terminal]
```

### 18.4 Import/Export Flow

```
Import: terminalHelper import tools.json
        |
        v
  [Read file or stdin]
        v
  [Parse JSON + validate schema]
        |
  Single tool? --> Insert one
  Array? --> Insert each
  Has "tools" wrapper? --> Unwrap (v1 compat)
        |
        v
  [BEGIN; INSERT tools + commands; COMMIT]
        v
  "Imported 3 tools (142 commands total)."


Export: terminalHelper export tmux
        |
        v
  [SELECT tool + commands from SQLite]
        v
  [Serialize to JSON]
        v
  [Write to stdout]
```

---

## 19. Implementation Sequence

### Phase 1: Foundation
1. Set up `build.zig` with vendored SQLite amalgamation
2. Implement `db.zig`: wrapper, schema DDL, migrations, CRUD
3. Implement `json.zig`: parse/validate/serialize tool JSON
4. Write tests: SQLite CRUD, JSON round-trip, FTS5 queries
5. **Milestone:** `zig build test` passes with SQLite linked

### Phase 2: CLI Skeleton
1. CLI argument parsing in `main.zig`
2. `import` command: JSON file -> validate -> SQLite
3. `export` command: SQLite -> JSON -> stdout
4. `list` command: query tools -> formatted stdout
5. `starter.zig`: compiled-in git, tmux, curl data
6. First-run: create DB, insert starter, print welcome
7. **Milestone:** Functional CLI for import/export/list

### Phase 3: TUI
1. `terminal.zig`: raw mode, input parsing, ANSI helpers, clipboard
2. `ui.zig`: drawing primitives
3. `screens/list.zig`: FTS5 search, tool browser
4. `screens/detail.zig`: command table, category grouping, copy
5. `screens/help.zig`: overlay
6. `app.zig`: state machine, main loop
7. **Milestone:** Full TUI with SQLite backend

### Phase 4: Claude Integration
1. `claude.zig`: detect CLI, prompts, subprocess, parse response
2. `add` command: Claude -> validate -> preview -> insert
3. `update` command: staleness -> Claude -> diff -> apply
4. Fallback mode (print prompt when Claude unavailable)
5. `u` keybinding in list view triggers update
6. **Milestone:** Full Claude-powered add/update

### Phase 5: Polish
1. `edit` command ($EDITOR integration)
2. `delete` command with confirmation
3. `search` CLI command (non-interactive FTS5)
4. `migrate` command (v1 JSON -> SQLite)
5. Edge case handling, error messages, terminal testing
6. **Milestone:** Feature-complete v1.0

### Phase 6: First-Run Experience
1. On first run: create DB, insert starters, print welcome
2. Welcome message: "Run `terminalHelper update` to expand via Claude"
3. End-to-end test: first run -> add tool -> update -> browse
4. **Milestone:** Ship-ready

---

## 20. Future Roadmap

### v1.1 — Shell Integration
- `eval "$(terminalHelper shell-init)"` adds a hotkey (Ctrl-H) for overlay mode
- `terminalHelper export | terminalHelper import -` for Unix-pipe workflows

### v1.2 — Smart Features
- Usage tracking: surface most-looked-up commands first
- "Did you mean?" suggestions for no-result searches
- Related tools cross-references (grep -> ripgrep, find -> fd)

### v1.3 — Team Features
- `terminalHelper sync <url>` pulls shared tool registry from a repo
- Personal annotations on commands
- Custom fields

### v2.0 — Direct LLM Integration (opt-in)
- API-based import with user-provided key (skip Claude Code dependency)
- Natural language lookup ("how do I undo a git commit?")
- Auto-discovery of tools in `$PATH`

---

## Appendix A: JSON Interchange Format

The JSON format used for import/export and Claude communication:

```json
{
  "name": "tmux",
  "description": "Terminal multiplexer",
  "github_url": "https://github.com/tmux/tmux",
  "tags": ["terminal", "multiplexer", "session"],
  "commands": [
    {
      "name": "new window",
      "shortcut": "Ctrl-b c",
      "description": "Create a new window",
      "usage": "tmux new-window",
      "category": "windows"
    }
  ]
}
```

Single tool objects and arrays of tools are both valid import formats. The v1 wrapper format (`{"version": 1, "tools": [...]}`) is accepted for backward compatibility.

## Appendix B: Migration from v1

```
$ terminalHelper migrate

Looking for v1 data at ~/.config/commandHelper/tools.json...
Found 12 tools (347 commands).

Migrating to SQLite database...
  Migrated: git (42 commands)
  Migrated: docker (38 commands)
  ...

Migrated 12 tools (347 commands) from v1 JSON.
Your v1 file has been preserved at ~/.config/commandHelper/tools.json
Delete it manually when satisfied with the migration.
```
