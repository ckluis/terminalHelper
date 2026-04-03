package db

// Seed populates the database with starter categories and tools.
// Only called on first run (DB just created).
func (d *DB) Seed() error {
	categories := []struct {
		Name      string
		SortOrder int
	}{
		{"Getting Started", 0},
		{"Cmux", 1},
		{"Files & Folders", 2},
		{"Text Editors", 3},
		{"Text & Search", 4},
		{"Remote & SSH", 5},
		{"Archives & Compression", 6},
		{"Networking", 7},
		{"Data & JSON", 8},
		{"System & Process", 9},
		{"Permissions & Security", 10},
		{"Version Control", 11},
		{"Terminal Workflow", 12},
		{"Scripting Basics", 13},
		{"Better Alternatives", 14},
		{"My Answers", 99},
	}

	catIDs := make(map[string]int64)
	for _, c := range categories {
		id, err := d.GetOrCreateCategory(c.Name, c.SortOrder)
		if err != nil {
			return err
		}
		catIDs[c.Name] = id
	}

	starters := []struct {
		Tool     Tool
		Commands []Command
	}{
		// ═══════════════════════════════════════════════════════
		// GETTING STARTED — The first things every new user needs
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "Terminal Basics", Description: "Essential concepts before you start", CategoryID: catIDs["Getting Started"], Source: "starter"},
			Commands: []Command{
				{Name: "where am I?", Cmd: "pwd", Description: "Print the directory you're currently in", CmdGroup: "Navigation"},
				{Name: "go to a folder", Cmd: "cd Documents", Description: "Change to the Documents directory", CmdGroup: "Navigation"},
				{Name: "go home", Cmd: "cd ~", Description: "Go back to your home directory", CmdGroup: "Navigation"},
				{Name: "go up one level", Cmd: "cd ..", Description: "Move to the parent directory", CmdGroup: "Navigation"},
				{Name: "see what's here", Cmd: "ls", Description: "List files in current directory", CmdGroup: "Looking around"},
				{Name: "see details", Cmd: "ls -la", Description: "List all files with sizes and dates", CmdGroup: "Looking around"},
				{Name: "read a file", Cmd: "cat file.txt", Description: "Display contents of a file", CmdGroup: "Looking around"},
				{Name: "clear the screen", Cmd: "clear", Description: "Clean up your terminal display", CmdGroup: "Housekeeping"},
				{Name: "cancel a command", Cmd: "Ctrl-C", Description: "Stop whatever is running right now", CmdGroup: "Housekeeping"},
				{Name: "previous command", Cmd: "↑ (up arrow)", Description: "Recall the last command you typed", CmdGroup: "Shortcuts"},
				{Name: "tab completion", Cmd: "Tab", Description: "Auto-complete file names and commands", CmdGroup: "Shortcuts"},
				{Name: "paste", Cmd: "Ctrl-V or Cmd-V", Description: "Paste text into the terminal", CmdGroup: "Shortcuts"},
			},
		},
		// micro moved to Text Editors category as the recommended pick
		{
			Tool: Tool{Name: "Pipes & Redirection", Description: "Connect commands together like building blocks", CategoryID: catIDs["Getting Started"], Source: "starter"},
			Commands: []Command{
				{Name: "pipe output", Cmd: "ls | grep txt", Description: "Send output of one command into another", CmdGroup: "Pipes"},
				{Name: "chain pipes", Cmd: "cat log.txt | grep error | wc -l", Description: "Count error lines: read file → filter → count", CmdGroup: "Pipes"},
				{Name: "save output to file", Cmd: "ls -la > filelist.txt", Description: "Write command output to a file (overwrites)", CmdGroup: "Redirection"},
				{Name: "append to file", Cmd: "echo 'new line' >> notes.txt", Description: "Add to the end of a file without overwriting", CmdGroup: "Redirection"},
				{Name: "use file as input", Cmd: "sort < names.txt", Description: "Feed a file as input to a command", CmdGroup: "Redirection"},
				{Name: "discard errors", Cmd: "find / -name '*.log' 2>/dev/null", Description: "Run command but hide error messages", CmdGroup: "Redirection"},
			},
		},
		{
			Tool: Tool{Name: "Installing Tools", Description: "How to add new tools to your terminal", CategoryID: catIDs["Getting Started"], Source: "starter"},
			Commands: []Command{
				{Name: "install with Homebrew", Cmd: "brew install toolname", Description: "Install a tool on macOS (most common way)", CmdGroup: "macOS"},
				{Name: "search Homebrew", Cmd: "brew search keyword", Description: "Find tools available in Homebrew", CmdGroup: "macOS"},
				{Name: "update Homebrew", Cmd: "brew update && brew upgrade", Description: "Update Homebrew and all installed tools", CmdGroup: "macOS"},
				{Name: "what's installed?", Cmd: "brew list", Description: "See all tools installed via Homebrew", CmdGroup: "macOS"},
				{Name: "install on Linux", Cmd: "sudo apt install toolname", Description: "Install a tool on Ubuntu/Debian Linux", CmdGroup: "Linux"},
				{Name: "check if installed", Cmd: "which toolname", Description: "See if a tool is installed and where it lives", CmdGroup: "General"},
				{Name: "check version", Cmd: "toolname --version", Description: "See which version of a tool you have", CmdGroup: "General"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// ═══════════════════════════════════════════════════════
		// CMUX — The terminal built for multitasking
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "Cmux Workspaces", Description: "Create, navigate, and manage workspaces in the sidebar", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "new workspace", Cmd: "⌘N", Description: "Create a new workspace"},
				{Name: "close workspace", Cmd: "⌘W", Description: "Close the current workspace"},
				{Name: "rename workspace", Cmd: "⌘⇧R", Description: "Rename the current workspace tab"},
				{Name: "next workspace", Cmd: "⌘⇧]", Description: "Switch to next workspace"},
				{Name: "previous workspace", Cmd: "⌘⇧[", Description: "Switch to previous workspace"},
				{Name: "jump to workspace 1-8", Cmd: "⌘1 through ⌘8", Description: "Jump directly to a workspace by number"},
				{Name: "jump to last workspace", Cmd: "⌘9", Description: "Jump to the last workspace"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Panes & Surfaces", Description: "Split panes, navigate between them, and manage tabs", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "split right", Cmd: "⌘D", Description: "Split the current pane to the right"},
				{Name: "split down", Cmd: "⌘⇧D", Description: "Split the current pane downward"},
				{Name: "focus pane left", Cmd: "⌘⇧⌥←", Description: "Move focus to the pane on the left"},
				{Name: "focus pane right", Cmd: "⌘⇧⌥→", Description: "Move focus to the pane on the right"},
				{Name: "focus pane up", Cmd: "⌘⇧⌥↑", Description: "Move focus to the pane above"},
				{Name: "focus pane down", Cmd: "⌘⇧⌥↓", Description: "Move focus to the pane below"},
				{Name: "new surface (tab)", Cmd: "⌘T", Description: "Open a new tab within the current pane"},
				{Name: "close surface", Cmd: "⌘⇧W", Description: "Close the current surface tab"},
				{Name: "next surface", Cmd: "⌘⇧}", Description: "Switch to next tab in pane"},
				{Name: "previous surface", Cmd: "⌘⇧{", Description: "Switch to previous tab in pane"},
				{Name: "jump to surface 1-8", Cmd: "⌘⇧1 through ⌘⇧8", Description: "Jump to a specific surface tab"},
				{Name: "jump to last surface", Cmd: "⌘⇧9", Description: "Jump to the last surface tab"},
				{Name: "split browser right", Cmd: "⌘⇧K", Description: "Open a browser pane to the right"},
				{Name: "split browser down", Cmd: "⌘⇧J", Description: "Open a browser pane below"},
				{Name: "open browser surface", Cmd: "⌘⇧B", Description: "Open a browser as a new surface"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Terminal", Description: "Find, copy, font, and scrollback controls", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "find text", Cmd: "⌘F", Description: "Search text in the terminal"},
				{Name: "find next", Cmd: "⌘G", Description: "Jump to next search match"},
				{Name: "find previous", Cmd: "⌘⇧G", Description: "Jump to previous search match"},
				{Name: "use selection for find", Cmd: "⌘E", Description: "Find the currently selected text"},
				{Name: "hide find bar", Cmd: "⎋ (Escape)", Description: "Close the find bar"},
				{Name: "copy", Cmd: "⌘C", Description: "Copy selected text"},
				{Name: "paste", Cmd: "⌘V", Description: "Paste from clipboard"},
				{Name: "clear scrollback", Cmd: "⌘K", Description: "Clear the terminal scrollback buffer"},
				{Name: "increase font size", Cmd: "⌘+", Description: "Make text larger"},
				{Name: "decrease font size", Cmd: "⌘-", Description: "Make text smaller"},
				{Name: "reset font size", Cmd: "⌘0", Description: "Reset text to default size"},
				{Name: "settings", Cmd: "⌘,", Description: "Open cmux settings"},
				{Name: "reload config", Cmd: "⌘⇧P", Description: "Reload cmux.json configuration without restarting"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Notifications", Description: "Get notified when agents finish or need attention", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "show notifications", Cmd: "⌘⇧I", Description: "Open the notifications panel"},
				{Name: "jump to unread", Cmd: "⌘⇧U", Description: "Jump to the pane with the latest notification"},
				{Name: "trigger flash", Cmd: "⌘⇧⌥N", Description: "Flash the notification ring on the current pane"},
				{Name: "send via CLI", Cmd: `cmux notify "Build done" "All tests passed"`, Description: "Send a notification from the command line"},
				{Name: "list notifications", Cmd: "cmux notify list", Description: "List all current notifications"},
				{Name: "clear notifications", Cmd: "cmux notify clear", Description: "Clear all notifications"},
				{Name: "send via OSC 777", Cmd: `printf '\x1b]777;notify;Title;Body\x1b\\'`, Description: "Send notification using RXVT escape sequence"},
				{Name: "send via OSC 99", Cmd: `printf '\x1b]99;id=1:title=Done:body=Ready\x1b\\'`, Description: "Send rich notification using Kitty protocol"},
			},
		},
		{
			Tool: Tool{Name: "Cmux CLI & Scripting", Description: "Automate cmux from the command line using the socket API", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "list workspaces", Cmd: "cmux workspace list", Description: "Show all open workspaces"},
				{Name: "current workspace", Cmd: "cmux workspace current", Description: "Get the currently active workspace"},
				{Name: "create workspace", Cmd: "cmux workspace new myproject", Description: "Create a new named workspace"},
				{Name: "switch workspace", Cmd: "cmux workspace select <id>", Description: "Switch to a specific workspace by ID"},
				{Name: "close workspace", Cmd: "cmux workspace close", Description: "Close the current workspace"},
				{Name: "split right", Cmd: "cmux split right", Description: "Create a new pane to the right"},
				{Name: "split down", Cmd: "cmux split down", Description: "Create a new pane below"},
				{Name: "list surfaces", Cmd: "cmux surface list", Description: "Show all panes across workspaces"},
				{Name: "focus surface", Cmd: "cmux surface focus <id>", Description: "Focus a specific surface by ID"},
				{Name: "send text", Cmd: `cmux send "ls -la"`, Description: "Type text into the focused terminal"},
				{Name: "send to specific pane", Cmd: `cmux send-surface <id> "npm test"`, Description: "Send text to a specific surface"},
				{Name: "send enter key", Cmd: "cmux send-key enter", Description: "Press Enter in the focused terminal"},
				{Name: "send key to surface", Cmd: "cmux send-key-surface <id> enter", Description: "Press a key in a specific surface"},
				{Name: "set status pill", Cmd: `cmux status set build "passing"`, Description: "Add a status indicator to the sidebar"},
				{Name: "clear status pill", Cmd: "cmux status clear build", Description: "Remove a status indicator"},
				{Name: "list status pills", Cmd: "cmux status list", Description: "Show all sidebar status entries"},
				{Name: "set progress bar", Cmd: "cmux progress set 0.75", Description: "Show progress bar (0.0 to 1.0)"},
				{Name: "clear progress bar", Cmd: "cmux progress clear", Description: "Remove the progress bar"},
				{Name: "add log entry", Cmd: `cmux log success "Deploy finished"`, Description: "Add a log line (info/progress/success/warning/error)"},
				{Name: "list log entries", Cmd: "cmux log list", Description: "Show all sidebar log entries"},
				{Name: "clear logs", Cmd: "cmux log clear", Description: "Clear all sidebar logs"},
				{Name: "dump sidebar state", Cmd: "cmux sidebar-state", Description: "Get all metadata: cwd, git branch, ports, status, logs"},
				{Name: "check if in cmux", Cmd: "cmux ping", Description: "Test if you're running inside cmux"},
				{Name: "identify session", Cmd: "cmux identify", Description: "Get window, workspace, pane, and surface context"},
				{Name: "list capabilities", Cmd: "cmux capabilities", Description: "Show available socket methods and access mode"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Workspace Layouts", Description: "Define reusable workspace configurations in cmux.json", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "project config", Cmd: "./cmux.json", Description: "Per-project config (takes precedence over global)"},
				{Name: "global config", Cmd: "~/.config/cmux/cmux.json", Description: "Global config (applies everywhere)"},
				{Name: "simple command", Cmd: `{"commands": [{"name": "build", "cmd": "make build"}]}`, Description: "Run a shell command from the sidebar"},
				{Name: "command with confirm", Cmd: `{"name": "deploy", "cmd": "deploy.sh", "confirm": true}`, Description: "Ask before running a dangerous command"},
				{Name: "command with keywords", Cmd: `{"name": "test", "keywords": ["check", "verify"], "cmd": "npm test"}`, Description: "Searchable command aliases"},
				{Name: "workspace layout", Cmd: `{"name": "dev", "workspace": {"layout": ...}}`, Description: "Define a multi-pane workspace layout"},
				{Name: "horizontal split", Cmd: `{"type": "split", "direction": "horizontal", "position": 0.5}`, Description: "Split layout node (position: 0.1-0.9)"},
				{Name: "vertical split", Cmd: `{"type": "split", "direction": "vertical", "position": 0.3}`, Description: "Vertical split with 30/70 ratio"},
				{Name: "pane with command", Cmd: `{"type": "pane", "surfaces": [{"cmd": "npm run dev"}]}`, Description: "Auto-run a command when workspace opens"},
				{Name: "pane with env vars", Cmd: `{"surfaces": [{"cmd": "node", "env": {"NODE_ENV": "dev"}}]}`, Description: "Set environment variables per surface"},
				{Name: "browser pane", Cmd: `{"surfaces": [{"url": "http://localhost:3000"}]}`, Description: "Open a browser alongside terminal panes"},
				{Name: "workspace restart", Cmd: `{"workspace": {"restart": "recreate"}}`, Description: "Behavior on re-open: switch, recreate, or confirm"},
				{Name: "workspace color", Cmd: `{"workspace": {"color": "#ff6600"}}`, Description: "Set sidebar tab color for the workspace"},
			},
		},
		{
			Tool: Tool{Name: "Cmux SSH & Remote", Description: "Run persistent remote sessions with agent support", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "ssh session", Cmd: "cmux ssh user@remote", Description: "Connect to a remote server with full cmux features"},
				{Name: "browser on remote", Cmd: "(automatic)", Description: "Browser panes route through remote network (localhost:3000 reaches remote)"},
				{Name: "remote notifications", Cmd: "(automatic)", Description: "Agent notifications from remote sessions appear in your local sidebar"},
				{Name: "remote agents", Cmd: "(automatic)", Description: "Spawn coding agents locally with computation on the remote box"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Claude Teams", Description: "Launch Claude Code teammate mode — multiple agents collaborating", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "launch claude teams", Cmd: "cmux claude-teams", Description: "Start Claude Code's teammate mode with one command"},
				{Name: "how it works", Cmd: "(automatic)", Description: "Fakes a tmux session, translates tmux commands into native cmux splits"},
				{Name: "teammate layout", Cmd: "(automatic)", Description: "Teammates stack vertically in a right column with sidebar metadata"},
				{Name: "teammate notifications", Cmd: "(automatic)", Description: "Each teammate gets notification rings when they need attention"},
				{Name: "jump to waiting agent", Cmd: "⌘⇧U", Description: "Jump to the teammate that needs your input"},
				{Name: "multi-agent manual", Cmd: "⌘D to split, run claude in each pane", Description: "Manual setup: split panes and run claude in each"},
			},
		},
		{
			Tool: Tool{Name: "Cmux OMO", Description: "Orchestrate Claude, GPT, and Gemini agents in parallel", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "launch omo", Cmd: "cmux omo", Description: "Start oh-my-openagent — orchestrates specialist agents"},
				{Name: "how it works", Cmd: "(automatic)", Description: "Uses same tmux shim as claude-teams, auto-installs the plugin"},
				{Name: "multi-model agents", Cmd: "(automatic)", Description: "Runs Claude, GPT, and Gemini agents simultaneously"},
				{Name: "notifications", Cmd: "(automatic)", Description: "All agent notifications route through cmux sidebar"},
			},
		},
		{
			Tool: Tool{Name: "Cmux + Claude Code", Description: "Hooks and workflows for Claude Code inside cmux", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "hook config", Cmd: "~/.config/claude/cmux-hook.sh", Description: "Shell script hook for Claude Code events"},
				{Name: "hook env: workspace", Cmd: "$CMUX_WORKSPACE_ID", Description: "Available in hooks — which workspace the task ran in"},
				{Name: "hook env: task name", Cmd: "$CMUX_TASK_NAME", Description: "Available in hooks — the name of the task"},
				{Name: "hook env: task status", Cmd: "$CMUX_TASK_STATUS", Description: "Available in hooks — whether the task succeeded or failed"},
				{Name: "notification on done", Cmd: `cmux notify "$CMUX_TASK_NAME" "Status: $CMUX_TASK_STATUS"`, Description: "Example hook: notify sidebar when Claude finishes"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Browser", Description: "Control the embedded browser from CLI or keyboard", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "open browser pane", Cmd: "⌘⇧B", Description: "Open a browser as a new surface"},
				{Name: "split browser right", Cmd: "⌘⇧K", Description: "Split a browser pane to the right"},
				{Name: "split browser down", Cmd: "⌘⇧J", Description: "Split a browser pane below"},
				{Name: "focus address bar", Cmd: "⌘L", Description: "Focus the browser's URL bar"},
				{Name: "back", Cmd: "⌘[", Description: "Navigate back"},
				{Name: "forward", Cmd: "⌘]", Description: "Navigate forward"},
				{Name: "reload", Cmd: "⌘R", Description: "Reload the current page"},
				{Name: "hard reload", Cmd: "⌘⇧R", Description: "Reload ignoring cache"},
				{Name: "dev tools", Cmd: "⌘⇧I", Description: "Open browser Developer Tools"},
				{Name: "open URL (CLI)", Cmd: `cmux browser open "http://localhost:3000"`, Description: "Open a URL via command line"},
				{Name: "navigate (CLI)", Cmd: `cmux browser navigate "http://localhost:3000/admin"`, Description: "Navigate to a URL via command line"},
				{Name: "snapshot DOM", Cmd: "cmux browser snapshot", Description: "Get the accessibility tree of the page"},
				{Name: "click element", Cmd: "cmux browser click <ref>", Description: "Click on a page element by reference"},
				{Name: "fill form", Cmd: `cmux browser fill <ref> "value"`, Description: "Type into a form field"},
				{Name: "run JavaScript", Cmd: `cmux browser eval "document.title"`, Description: "Execute JavaScript in the browser"},
				{Name: "read console", Cmd: "cmux browser console", Description: "Read the browser's console log"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Extras", Description: "Themes, markdown viewer, browser import, and more", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "browse themes", Cmd: "cmux themes", Description: "Browse and apply bundled Ghostty themes"},
				{Name: "minimal mode", Cmd: "(Settings or Command Palette)", Description: "Hide titlebar for distraction-free terminal"},
				{Name: "import browser cookies", Cmd: "(Settings > Browser Import)", Description: "Import cookies from Chrome, Arc, Brave, Firefox, Safari (20+ browsers)"},
				{Name: "markdown viewer", Cmd: "(drag .md file into cmux)", Description: "View markdown with live file watching"},
				{Name: "vi copy mode", Cmd: "(in terminal scrollback)", Description: "Vi-style keyboard selection for copying from scrollback"},
				{Name: "custom notification sounds", Cmd: "(Settings > Notifications)", Description: "Set custom sounds for different notification types"},
				{Name: "all-surfaces search", Cmd: "⌘P", Description: "Search across all open surfaces"},
			},
		},
		{
			Tool: Tool{Name: "Cmux Environment", Description: "Environment variables set automatically inside cmux", CategoryID: catIDs["Cmux"], Source: "starter"},
			Commands: []Command{
				{Name: "socket path", Cmd: "echo $CMUX_SOCKET_PATH", Description: "Path to the cmux Unix socket"},
				{Name: "workspace ID", Cmd: "echo $CMUX_WORKSPACE_ID", Description: "ID of the current workspace"},
				{Name: "surface ID", Cmd: "echo $CMUX_SURFACE_ID", Description: "ID of the current surface/pane"},
				{Name: "terminal type", Cmd: "echo $TERM", Description: "Set to xterm-ghostty"},
				{Name: "program name", Cmd: "echo $TERM_PROGRAM", Description: "Set to ghostty"},
				{Name: "override socket mode", Cmd: "CMUX_SOCKET_MODE=allowAll", Description: "Allow any local process to use the socket API"},
				{Name: "check if in cmux", Cmd: `[ -n "$CMUX_WORKSPACE_ID" ] && echo "in cmux"`, Description: "Detect if running inside cmux in a script"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// FILES & FOLDERS
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "ls", Description: "List directory contents", CategoryID: catIDs["Files & Folders"], Source: "starter"},
			Commands: []Command{
				{Name: "list files", Cmd: "ls", Description: "Show files in current directory"},
				{Name: "list all files", Cmd: "ls -la", Description: "Show all files including hidden, with details"},
				{Name: "list by date", Cmd: "ls -lt", Description: "Sort files by modification time, newest first"},
				{Name: "list by size", Cmd: "ls -lS", Description: "Sort files by size, largest first"},
				{Name: "human readable sizes", Cmd: "ls -lh", Description: "Show file sizes in KB/MB/GB"},
			},
		},
		{
			Tool: Tool{Name: "cp", Description: "Copy files and directories", CategoryID: catIDs["Files & Folders"], Source: "starter"},
			Commands: []Command{
				{Name: "copy a file", Cmd: "cp source.txt dest.txt", Description: "Copy one file to another location"},
				{Name: "copy a folder", Cmd: "cp -r myfolder/ backup/", Description: "Copy a directory and everything inside it"},
				{Name: "copy with confirmation", Cmd: "cp -i file.txt dest/", Description: "Ask before overwriting existing files"},
			},
		},
		{
			Tool: Tool{Name: "mv", Description: "Move or rename files", CategoryID: catIDs["Files & Folders"], Source: "starter"},
			Commands: []Command{
				{Name: "rename a file", Cmd: "mv old.txt new.txt", Description: "Rename a file"},
				{Name: "move to folder", Cmd: "mv file.txt Documents/", Description: "Move a file into a directory"},
				{Name: "move with confirmation", Cmd: "mv -i file.txt dest/", Description: "Ask before overwriting"},
			},
		},
		{
			Tool: Tool{Name: "rm", Description: "Remove files", CategoryID: catIDs["Files & Folders"], Source: "starter"},
			Commands: []Command{
				{Name: "delete a file", Cmd: "rm file.txt", Description: "Delete a file permanently", SafetyWarning: "This permanently deletes the file. No undo."},
				{Name: "delete a folder", Cmd: "rm -r myfolder/", Description: "Delete a directory and everything inside", SafetyWarning: "Deletes the entire directory tree. No undo."},
				{Name: "delete with confirmation", Cmd: "rm -i file.txt", Description: "Ask before each deletion"},
			},
		},
		{
			Tool: Tool{Name: "find", Description: "Search for files in directory hierarchy", CategoryID: catIDs["Files & Folders"], Source: "starter"},
			Commands: []Command{
				{Name: "find files by name", Cmd: `find . -name "*.txt"`, Description: "Find all .txt files in current directory and below", CmdGroup: "Search by name"},
				{Name: "find files by type", Cmd: "find . -type f", Description: "Find only files (not directories)"},
				{Name: "find directories", Cmd: "find . -type d", Description: "Find only directories"},
				{Name: "find large files", Cmd: "find . -size +100M", Description: "Find files larger than 100MB", CmdGroup: "Search by size"},
				{Name: "find empty files", Cmd: "find . -empty", Description: "Find empty files and directories"},
				{Name: "find recent files", Cmd: "find . -mtime -7", Description: "Find files modified in the last 7 days", CmdGroup: "Search by date"},
				{Name: "find and delete", Cmd: `find . -name "*.tmp" -delete`, Description: "Find and delete matching files", SafetyWarning: "Permanently deletes matching files. No undo."},
			},
		},
		{
			Tool: Tool{Name: "du", Description: "Show directory sizes", CategoryID: catIDs["Files & Folders"], Source: "starter"},
			Commands: []Command{
				{Name: "folder size", Cmd: "du -sh myfolder/", Description: "Show total size of a directory"},
				{Name: "largest folders", Cmd: "du -sh */ | sort -rh | head -10", Description: "Find the 10 largest folders"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// TEXT & SEARCH
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "grep", Description: "Search text inside files", CategoryID: catIDs["Text & Search"], Source: "starter"},
			Commands: []Command{
				{Name: "search in file", Cmd: `grep "pattern" file.txt`, Description: "Find lines containing a pattern"},
				{Name: "search recursively", Cmd: `grep -r "pattern" .`, Description: "Search in all files in current directory and below"},
				{Name: "case insensitive", Cmd: `grep -i "pattern" file.txt`, Description: "Search ignoring upper/lower case"},
				{Name: "show line numbers", Cmd: `grep -n "pattern" file.txt`, Description: "Show which line number each match is on"},
				{Name: "count matches", Cmd: `grep -c "pattern" file.txt`, Description: "Count how many lines match"},
				{Name: "invert match", Cmd: `grep -v "pattern" file.txt`, Description: "Show lines that do NOT match"},
			},
		},
		{
			Tool: Tool{Name: "head", Description: "Show the beginning of a file", CategoryID: catIDs["Text & Search"], Source: "starter"},
			Commands: []Command{
				{Name: "first 10 lines", Cmd: "head file.txt", Description: "Show first 10 lines (default)"},
				{Name: "first N lines", Cmd: "head -n 20 file.txt", Description: "Show first 20 lines"},
			},
		},
		{
			Tool: Tool{Name: "tail", Description: "Show the end of a file", CategoryID: catIDs["Text & Search"], Source: "starter"},
			Commands: []Command{
				{Name: "last 10 lines", Cmd: "tail file.txt", Description: "Show last 10 lines (default)"},
				{Name: "last N lines", Cmd: "tail -n 20 file.txt", Description: "Show last 20 lines"},
				{Name: "follow a log", Cmd: "tail -f logfile.log", Description: "Watch a file for new lines (great for logs)"},
			},
		},
		{
			Tool: Tool{Name: "wc", Description: "Count words, lines, and characters", CategoryID: catIDs["Text & Search"], Source: "starter"},
			Commands: []Command{
				{Name: "count lines", Cmd: "wc -l file.txt", Description: "Count number of lines in a file"},
				{Name: "count words", Cmd: "wc -w file.txt", Description: "Count number of words"},
				{Name: "count characters", Cmd: "wc -c file.txt", Description: "Count number of bytes/characters"},
			},
		},
		{
			Tool: Tool{Name: "sort", Description: "Sort lines of text", CategoryID: catIDs["Text & Search"], Source: "starter"},
			Commands: []Command{
				{Name: "sort alphabetically", Cmd: "sort file.txt", Description: "Sort lines A-Z"},
				{Name: "sort reverse", Cmd: "sort -r file.txt", Description: "Sort lines Z-A"},
				{Name: "sort numerically", Cmd: "sort -n file.txt", Description: "Sort by number value (1, 2, 10 not 1, 10, 2)"},
				{Name: "sort unique", Cmd: "sort -u file.txt", Description: "Sort and remove duplicate lines"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// DATA & JSON
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "curl", Description: "Transfer data from URLs", CategoryID: catIDs["Data & JSON"], Source: "starter"},
			Commands: []Command{
				{Name: "download a page", Cmd: "curl https://example.com", Description: "Fetch a web page and print it"},
				{Name: "download a file", Cmd: "curl -O https://example.com/file.zip", Description: "Download and save with original filename"},
				{Name: "save to file", Cmd: "curl -o output.html https://example.com", Description: "Download and save with custom filename"},
				{Name: "follow redirects", Cmd: "curl -L https://example.com", Description: "Follow HTTP redirects automatically"},
				{Name: "show headers", Cmd: "curl -I https://example.com", Description: "Show only HTTP headers"},
				{Name: "send POST data", Cmd: `curl -X POST -d '{"key":"value"}' https://api.example.com`, Description: "Send a POST request with JSON data"},
			},
		},
		{
			Tool: Tool{Name: "jq", Description: "Process and format JSON data", CategoryID: catIDs["Data & JSON"], Source: "starter"},
			Commands: []Command{
				{Name: "pretty print", Cmd: "cat data.json | jq .", Description: "Format JSON nicely with colors"},
				{Name: "extract a field", Cmd: `cat data.json | jq '.name'`, Description: "Get a specific field from JSON"},
				{Name: "array elements", Cmd: `cat data.json | jq '.items[]'`, Description: "Loop through array elements"},
				{Name: "filter results", Cmd: `cat data.json | jq '.items[] | select(.age > 30)'`, Description: "Filter array by condition"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// SYSTEM & PROCESS
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "ps", Description: "Show running processes", CategoryID: catIDs["System & Process"], Source: "starter"},
			Commands: []Command{
				{Name: "all processes", Cmd: "ps aux", Description: "Show all running processes with details"},
				{Name: "find a process", Cmd: "ps aux | grep python", Description: "Search for a specific process by name"},
				{Name: "tree view", Cmd: "ps auxf", Description: "Show processes in a tree structure"},
			},
		},
		{
			Tool: Tool{Name: "kill", Description: "Stop running processes", CategoryID: catIDs["System & Process"], Source: "starter"},
			Commands: []Command{
				{Name: "stop a process", Cmd: "kill 1234", Description: "Send stop signal to process with ID 1234", SafetyWarning: "Stops the process. Unsaved work may be lost."},
				{Name: "force stop", Cmd: "kill -9 1234", Description: "Force kill a process that won't stop", SafetyWarning: "Force kills immediately. No cleanup. Use as last resort."},
				{Name: "stop by name", Cmd: "pkill python", Description: "Stop all processes matching a name", SafetyWarning: "Stops ALL matching processes."},
			},
		},
		{
			Tool: Tool{Name: "df", Description: "Show disk space usage", CategoryID: catIDs["System & Process"], Source: "starter"},
			Commands: []Command{
				{Name: "disk usage", Cmd: "df -h", Description: "Show disk space in human-readable format (GB/MB)"},
			},
		},
		{
			Tool: Tool{Name: "chmod", Description: "Change file permissions", CategoryID: catIDs["System & Process"], Source: "starter"},
			Commands: []Command{
				{Name: "make executable", Cmd: "chmod +x script.sh", Description: "Allow a file to be run as a program"},
				{Name: "read only", Cmd: "chmod 444 file.txt", Description: "Make a file read-only for everyone"},
				{Name: "owner full access", Cmd: "chmod 700 private/", Description: "Give only you full access to a directory"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// VERSION CONTROL
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "git", Description: "Version control system", CategoryID: catIDs["Version Control"], Source: "starter"},
			Commands: []Command{
				{Name: "check status", Cmd: "git status", Description: "See what files have changed", CmdGroup: "Basics"},
				{Name: "stage changes", Cmd: "git add .", Description: "Stage all changes for commit", CmdGroup: "Basics"},
				{Name: "commit", Cmd: `git commit -m "your message"`, Description: "Save staged changes with a message", CmdGroup: "Basics"},
				{Name: "push", Cmd: "git push", Description: "Upload commits to remote repository", CmdGroup: "Basics"},
				{Name: "pull", Cmd: "git pull", Description: "Download and merge remote changes", CmdGroup: "Basics"},
				{Name: "clone a repo", Cmd: "git clone https://github.com/user/repo", Description: "Download a repository from GitHub", CmdGroup: "Basics"},
				{Name: "view history", Cmd: "git log --oneline", Description: "See recent commits in one line each", CmdGroup: "History"},
				{Name: "see changes", Cmd: "git diff", Description: "Show what changed in modified files", CmdGroup: "History"},
				{Name: "create branch", Cmd: "git checkout -b my-feature", Description: "Create and switch to a new branch", CmdGroup: "Branches"},
				{Name: "switch branch", Cmd: "git checkout main", Description: "Switch to an existing branch", CmdGroup: "Branches"},
				{Name: "undo last commit", Cmd: "git reset --soft HEAD~1", Description: "Undo last commit but keep changes"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// TERMINAL WORKFLOW
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "tmux", Description: "Terminal multiplexer — split your terminal", CategoryID: catIDs["Terminal Workflow"], Source: "starter"},
			Commands: []Command{
				{Name: "new session", Cmd: "tmux new -s work", Description: "Start a new named session", CmdGroup: "Sessions"},
				{Name: "list sessions", Cmd: "tmux ls", Description: "Show all active sessions", CmdGroup: "Sessions"},
				{Name: "attach session", Cmd: "tmux attach -t work", Description: "Reconnect to a named session", CmdGroup: "Sessions"},
				{Name: "split horizontal", Cmd: "Ctrl-b \"", Description: "Split pane horizontally", CmdGroup: "Panes"},
				{Name: "split vertical", Cmd: "Ctrl-b %", Description: "Split pane vertically", CmdGroup: "Panes"},
				{Name: "switch pane", Cmd: "Ctrl-b arrow", Description: "Move between panes", CmdGroup: "Panes"},
				{Name: "new window", Cmd: "Ctrl-b c", Description: "Create a new window", CmdGroup: "Windows"},
				{Name: "next window", Cmd: "Ctrl-b n", Description: "Switch to next window", CmdGroup: "Windows"},
				{Name: "detach", Cmd: "Ctrl-b d", Description: "Detach from session (keeps running)"},
			},
		},
		{
			Tool: Tool{Name: "history", Description: "View and reuse previous commands", CategoryID: catIDs["Terminal Workflow"], Source: "starter"},
			Commands: []Command{
				{Name: "show history", Cmd: "history", Description: "Show all previous commands"},
				{Name: "search history", Cmd: "Ctrl-r then type", Description: "Search through previous commands interactively"},
				{Name: "run last command", Cmd: "!!", Description: "Repeat the last command you ran"},
				{Name: "run by number", Cmd: "!42", Description: "Run command number 42 from history"},
			},
		},
		{
			Tool: Tool{Name: "alias", Description: "Create shortcuts for long commands", CategoryID: catIDs["Terminal Workflow"], Source: "starter"},
			Commands: []Command{
				{Name: "create an alias", Cmd: `alias ll="ls -la"`, Description: "Make 'll' a shortcut for 'ls -la'"},
				{Name: "see all aliases", Cmd: "alias", Description: "List all currently defined aliases"},
				{Name: "remove an alias", Cmd: "unalias ll", Description: "Remove the 'll' shortcut"},
				{Name: "make permanent", Cmd: `echo 'alias ll="ls -la"' >> ~/.zshrc`, Description: "Save alias so it works in every new terminal"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// ═══════════════════════════════════════════════════════
		// TEXT EDITORS
		// micro is recommended (AccessCount=1 sorts it first)
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{
				Name:        "micro",
				Description: "★ Recommended — uses Ctrl-S/C/V/Z like every other editor. No learning curve.",
				CategoryID:  catIDs["Text Editors"],
				Source:      "starter",
				AccessCount: 1, // sorts first
			},
			Commands: []Command{
				{Name: "open a file", Cmd: "micro file.txt", Description: "Open a file for editing (creates if new)"},
				{Name: "save", Cmd: "Ctrl-S", Description: "Save the current file"},
				{Name: "quit", Cmd: "Ctrl-Q", Description: "Close the editor"},
				{Name: "copy", Cmd: "Ctrl-C", Description: "Copy selected text"},
				{Name: "paste", Cmd: "Ctrl-V", Description: "Paste copied text"},
				{Name: "cut", Cmd: "Ctrl-X", Description: "Cut selected text"},
				{Name: "undo", Cmd: "Ctrl-Z", Description: "Undo last change"},
				{Name: "redo", Cmd: "Ctrl-Y", Description: "Redo last undone change"},
				{Name: "find text", Cmd: "Ctrl-F", Description: "Search for text in the file"},
				{Name: "find and replace", Cmd: "Ctrl-H", Description: "Search and replace text"},
				{Name: "go to line", Cmd: "Ctrl-G", Description: "Jump to a specific line number"},
				{Name: "select all", Cmd: "Ctrl-A", Description: "Select all text in the file"},
				{Name: "open command bar", Cmd: "Ctrl-E", Description: "Open micro's command prompt for advanced features"},
				{Name: "split view", Cmd: "Ctrl-E then hsplit file.txt", Description: "Open a second file in a split view"},
				{Name: "install micro", Cmd: "brew install micro", Description: "Install micro on macOS via Homebrew"},
				{Name: "install micro (Linux)", Cmd: "curl https://getmic.ro | bash", Description: "Install micro on Linux"},
				{Name: "set as default editor", Cmd: "export EDITOR=micro", Description: "Make micro your default editor (add to ~/.zshrc)"},
			},
		},
		{
			Tool: Tool{Name: "nano", Description: "Simple editor, pre-installed on most systems", CategoryID: catIDs["Text Editors"], Source: "starter"},
			Commands: []Command{
				{Name: "open a file", Cmd: "nano file.txt", Description: "Open a file for editing"},
				{Name: "save", Cmd: "Ctrl-O then Enter", Description: "Write the file to disk"},
				{Name: "quit", Cmd: "Ctrl-X", Description: "Exit nano"},
				{Name: "cut a line", Cmd: "Ctrl-K", Description: "Cut the current line"},
				{Name: "paste", Cmd: "Ctrl-U", Description: "Paste the cut line"},
				{Name: "search", Cmd: "Ctrl-W", Description: "Search for text"},
				{Name: "go to line", Cmd: "Ctrl-_ then line number", Description: "Jump to a specific line"},
				{Name: "install", Cmd: "brew install nano", Description: "Install nano (usually pre-installed)"},
			},
		},
		{
			Tool: Tool{Name: "vim", Description: "Powerful editor with a learning curve — worth it if you invest the time", CategoryID: catIDs["Text Editors"], Source: "starter"},
			Commands: []Command{
				{Name: "open a file", Cmd: "vim file.txt", Description: "Open a file in vim"},
				{Name: "enter insert mode", Cmd: "i", Description: "Start typing text (press i first!)"},
				{Name: "exit insert mode", Cmd: "Esc", Description: "Go back to normal mode"},
				{Name: "save", Cmd: ":w then Enter", Description: "Write the file to disk"},
				{Name: "quit", Cmd: ":q then Enter", Description: "Exit vim (must save first or use :q!)"},
				{Name: "save and quit", Cmd: ":wq then Enter", Description: "Save and exit in one command"},
				{Name: "quit without saving", Cmd: ":q! then Enter", Description: "Exit and discard all changes"},
				{Name: "undo", Cmd: "u", Description: "Undo the last change (in normal mode)"},
				{Name: "search", Cmd: "/pattern then Enter", Description: "Search for text (n for next match)"},
				{Name: "delete a line", Cmd: "dd", Description: "Delete the current line (in normal mode)"},
				{Name: "copy a line", Cmd: "yy", Description: "Copy the current line"},
				{Name: "paste", Cmd: "p", Description: "Paste after the cursor"},
			},
		},
		{
			Tool: Tool{Name: "helix", Description: "Modern editor with built-in code intelligence — good vim alternative", CategoryID: catIDs["Text Editors"], Source: "starter"},
			Commands: []Command{
				{Name: "open a file", Cmd: "hx file.txt", Description: "Open a file in helix"},
				{Name: "save", Cmd: ":w then Enter", Description: "Write the file to disk"},
				{Name: "quit", Cmd: ":q then Enter", Description: "Exit helix"},
				{Name: "select mode", Cmd: "v", Description: "Start selecting text"},
				{Name: "search", Cmd: "/pattern then Enter", Description: "Search for text"},
				{Name: "file picker", Cmd: "Space f", Description: "Open the file picker to switch files"},
				{Name: "command palette", Cmd: "Space ?", Description: "Show all available commands"},
				{Name: "install", Cmd: "brew install helix", Description: "Install helix via Homebrew"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// REMOTE & SSH
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "ssh", Description: "Securely connect to remote computers", CategoryID: catIDs["Remote & SSH"], Source: "starter"},
			Commands: []Command{
				{Name: "connect to server", Cmd: "ssh user@hostname", Description: "Log into a remote machine"},
				{Name: "connect on port", Cmd: "ssh -p 2222 user@hostname", Description: "Connect using a non-default port"},
				{Name: "run remote command", Cmd: "ssh user@hostname ls /var/log", Description: "Run a command on the remote machine without logging in"},
				{Name: "generate key pair", Cmd: "ssh-keygen -t ed25519", Description: "Create a new SSH key for passwordless login"},
				{Name: "copy key to server", Cmd: "ssh-copy-id user@hostname", Description: "Set up passwordless login to a server"},
				{Name: "tunnel a port", Cmd: "ssh -L 8080:localhost:80 user@hostname", Description: "Forward a remote port to your local machine"},
			},
		},
		{
			Tool: Tool{Name: "scp", Description: "Copy files between computers over SSH", CategoryID: catIDs["Remote & SSH"], Source: "starter"},
			Commands: []Command{
				{Name: "upload a file", Cmd: "scp file.txt user@hostname:/path/", Description: "Copy a local file to a remote server"},
				{Name: "download a file", Cmd: "scp user@hostname:/path/file.txt .", Description: "Copy a remote file to your current directory"},
				{Name: "copy a folder", Cmd: "scp -r myfolder/ user@hostname:/path/", Description: "Copy an entire directory recursively"},
			},
		},
		{
			Tool: Tool{Name: "rsync", Description: "Smart file sync between locations", CategoryID: catIDs["Remote & SSH"], Source: "starter"},
			Commands: []Command{
				{Name: "sync to remote", Cmd: "rsync -avz ./local/ user@host:/remote/", Description: "Sync a folder to a remote server (only copies changes)"},
				{Name: "sync from remote", Cmd: "rsync -avz user@host:/remote/ ./local/", Description: "Sync a remote folder to your machine"},
				{Name: "dry run", Cmd: "rsync -avzn ./local/ user@host:/remote/", Description: "Preview what would be synced without doing it"},
				{Name: "delete extra files", Cmd: "rsync -avz --delete ./local/ /backup/", Description: "Sync and remove files in destination that aren't in source", SafetyWarning: "Deletes files in the destination that don't exist in source."},
				{Name: "install", Cmd: "brew install rsync", Description: "Install rsync via Homebrew"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// ARCHIVES & COMPRESSION
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "tar", Description: "Create and extract archive files", CategoryID: catIDs["Archives & Compression"], Source: "starter"},
			Commands: []Command{
				{Name: "create archive", Cmd: "tar -czf archive.tar.gz myfolder/", Description: "Compress a folder into a .tar.gz file"},
				{Name: "extract archive", Cmd: "tar -xzf archive.tar.gz", Description: "Extract a .tar.gz file"},
				{Name: "list contents", Cmd: "tar -tzf archive.tar.gz", Description: "See what's inside without extracting"},
				{Name: "extract to folder", Cmd: "tar -xzf archive.tar.gz -C /destination/", Description: "Extract to a specific directory"},
			},
		},
		{
			Tool: Tool{Name: "zip", Description: "Create zip archives", CategoryID: catIDs["Archives & Compression"], Source: "starter"},
			Commands: []Command{
				{Name: "zip a folder", Cmd: "zip -r archive.zip myfolder/", Description: "Compress a folder into a .zip file"},
				{Name: "zip files", Cmd: "zip archive.zip file1.txt file2.txt", Description: "Add specific files to a zip"},
				{Name: "unzip", Cmd: "unzip archive.zip", Description: "Extract a .zip file"},
				{Name: "list contents", Cmd: "unzip -l archive.zip", Description: "See what's inside without extracting"},
			},
		},
		{
			Tool: Tool{Name: "gzip", Description: "Compress individual files", CategoryID: catIDs["Archives & Compression"], Source: "starter"},
			Commands: []Command{
				{Name: "compress a file", Cmd: "gzip file.txt", Description: "Compress file.txt into file.txt.gz (removes original)"},
				{Name: "decompress", Cmd: "gunzip file.txt.gz", Description: "Decompress back to file.txt"},
				{Name: "keep original", Cmd: "gzip -k file.txt", Description: "Compress but keep the original file too"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// NETWORKING
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "ping", Description: "Test if a server is reachable", CategoryID: catIDs["Networking"], Source: "starter"},
			Commands: []Command{
				{Name: "ping a server", Cmd: "ping google.com", Description: "Check if a server is responding (Ctrl-C to stop)"},
				{Name: "ping 5 times", Cmd: "ping -c 5 google.com", Description: "Send exactly 5 pings then stop"},
			},
		},
		{
			Tool: Tool{Name: "wget", Description: "Download files from the internet", CategoryID: catIDs["Networking"], Source: "starter"},
			Commands: []Command{
				{Name: "download a file", Cmd: "wget https://example.com/file.zip", Description: "Download and save a file"},
				{Name: "download to name", Cmd: "wget -O myfile.zip https://example.com/file.zip", Description: "Download and save with a custom name"},
				{Name: "resume download", Cmd: "wget -c https://example.com/largefile.zip", Description: "Continue a partially downloaded file"},
				{Name: "download a website", Cmd: "wget -r -l 2 https://example.com", Description: "Download a website for offline browsing (2 levels deep)"},
				{Name: "install", Cmd: "brew install wget", Description: "Install wget via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "ifconfig", Description: "Show network interface information", CategoryID: catIDs["Networking"], Source: "starter"},
			Commands: []Command{
				{Name: "show all interfaces", Cmd: "ifconfig", Description: "Display all network interfaces and their IP addresses"},
				{Name: "show specific", Cmd: "ifconfig en0", Description: "Show details for a specific interface (en0 is usually WiFi on Mac)"},
			},
		},
		{
			Tool: Tool{Name: "netstat", Description: "Show network connections", CategoryID: catIDs["Networking"], Source: "starter"},
			Commands: []Command{
				{Name: "listening ports", Cmd: "netstat -an | grep LISTEN", Description: "Show which ports your computer is listening on"},
				{Name: "all connections", Cmd: "netstat -an", Description: "Show all active network connections"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// PERMISSIONS & SECURITY
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "sudo", Description: "Run commands as administrator", CategoryID: catIDs["Permissions & Security"], Source: "starter"},
			Commands: []Command{
				{Name: "run as admin", Cmd: "sudo command", Description: "Run any command with administrator privileges", SafetyWarning: "Runs with full system access. Be careful what you run."},
				{Name: "edit protected file", Cmd: "sudo micro /etc/hosts", Description: "Edit a system file that requires admin access"},
				{Name: "become root", Cmd: "sudo -s", Description: "Open a shell as the root user", SafetyWarning: "Every command runs as admin until you type 'exit'."},
			},
		},
		{
			Tool: Tool{Name: "whoami", Description: "Show your current username", CategoryID: catIDs["Permissions & Security"], Source: "starter"},
			Commands: []Command{
				{Name: "current user", Cmd: "whoami", Description: "Print which user you are logged in as"},
				{Name: "user details", Cmd: "id", Description: "Show your user ID, group ID, and groups"},
			},
		},
		{
			Tool: Tool{Name: "chown", Description: "Change file ownership", CategoryID: catIDs["Permissions & Security"], Source: "starter"},
			Commands: []Command{
				{Name: "change owner", Cmd: "chown user file.txt", Description: "Make a file owned by a different user", SafetyWarning: "May require sudo. Changing ownership can lock you out."},
				{Name: "change owner + group", Cmd: "chown user:group file.txt", Description: "Change both owner and group"},
				{Name: "change folder recursively", Cmd: "chown -R user myfolder/", Description: "Change ownership for a folder and everything inside"},
			},
		},

		// ═══════════════════════════════════════════════════════
		// SCRIPTING BASICS
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "echo", Description: "Print text to the terminal", CategoryID: catIDs["Scripting Basics"], Source: "starter"},
			Commands: []Command{
				{Name: "print text", Cmd: `echo "Hello world"`, Description: "Print a message"},
				{Name: "print variable", Cmd: `echo $HOME`, Description: "Print the value of an environment variable"},
				{Name: "print to file", Cmd: `echo "line of text" >> notes.txt`, Description: "Append text to a file"},
				{Name: "no newline", Cmd: `echo -n "no newline"`, Description: "Print without adding a newline at the end"},
			},
		},
		{
			Tool: Tool{Name: "Environment Variables", Description: "Set and use variables in the shell", CategoryID: catIDs["Scripting Basics"], Source: "starter"},
			Commands: []Command{
				{Name: "set a variable", Cmd: `MY_NAME="Alice"`, Description: "Create a variable (no spaces around =)"},
				{Name: "use a variable", Cmd: `echo "Hello $MY_NAME"`, Description: "Reference a variable with $ prefix"},
				{Name: "export for subprocesses", Cmd: `export MY_NAME="Alice"`, Description: "Make variable available to programs you run"},
				{Name: "see all variables", Cmd: "env", Description: "List all environment variables"},
				{Name: "see PATH", Cmd: "echo $PATH", Description: "Show the directories your shell searches for commands"},
				{Name: "set permanent variable", Cmd: `echo 'export MY_VAR="value"' >> ~/.zshrc`, Description: "Save a variable so it persists across terminal sessions"},
			},
		},
		{
			Tool: Tool{Name: "Shell Scripts", Description: "Save and run sequences of commands", CategoryID: catIDs["Scripting Basics"], Source: "starter"},
			Commands: []Command{
				{Name: "create a script", Cmd: `echo '#!/bin/bash\necho "Hello"' > myscript.sh`, Description: "Write a simple script file"},
				{Name: "make executable", Cmd: "chmod +x myscript.sh", Description: "Allow the script to be run"},
				{Name: "run a script", Cmd: "./myscript.sh", Description: "Execute the script"},
				{Name: "if statement", Cmd: `if [ -f "file.txt" ]; then echo "exists"; fi`, Description: "Check if a file exists"},
				{Name: "for loop", Cmd: `for f in *.txt; do echo "$f"; done`, Description: "Loop through all .txt files"},
				{Name: "while loop", Cmd: `while read line; do echo "$line"; done < file.txt`, Description: "Process a file line by line"},
			},
		},

		// BETTER ALTERNATIVES — Modern tools that replace defaults
		// ═══════════════════════════════════════════════════════
		{
			Tool: Tool{Name: "bat", Description: "Better cat — file viewer with syntax highlighting", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "view a file", Cmd: "bat file.txt", Description: "Display file with syntax colors and line numbers"},
				{Name: "view with no line nums", Cmd: "bat -p file.txt", Description: "Plain output, just syntax colors"},
				{Name: "view multiple files", Cmd: "bat file1.txt file2.txt", Description: "Show files one after another"},
				{Name: "show hidden chars", Cmd: "bat -A file.txt", Description: "Show tabs, spaces, and line endings"},
				{Name: "install", Cmd: "brew install bat", Description: "Install bat via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "eza", Description: "Better ls — modern file listing with colors and icons", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "list files", Cmd: "eza", Description: "Colorful file listing"},
				{Name: "detailed list", Cmd: "eza -la", Description: "All files with details, git status, and icons"},
				{Name: "tree view", Cmd: "eza --tree", Description: "Show directory tree with colors"},
				{Name: "sort by date", Cmd: "eza -la --sort=modified", Description: "List files by modification date"},
				{Name: "install", Cmd: "brew install eza", Description: "Install eza via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "fd", Description: "Better find — simple and fast file search", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "find by name", Cmd: `fd "*.txt"`, Description: "Find all .txt files (no confusing flags needed)"},
				{Name: "find by extension", Cmd: "fd -e py", Description: "Find all Python files"},
				{Name: "find directories", Cmd: "fd -t d photos", Description: "Find directories named 'photos'"},
				{Name: "find large files", Cmd: "fd -S +100M", Description: "Find files larger than 100MB"},
				{Name: "find and run", Cmd: `fd -e log -x rm`, Description: "Find all .log files and delete them", SafetyWarning: "Deletes every matching file. Check first with fd alone."},
				{Name: "install", Cmd: "brew install fd", Description: "Install fd via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "ripgrep", Description: "Better grep — blazing fast text search", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "search for text", Cmd: `rg "pattern"`, Description: "Search all files in current directory and below"},
				{Name: "case insensitive", Cmd: `rg -i "pattern"`, Description: "Search ignoring upper/lower case"},
				{Name: "search specific type", Cmd: `rg -t py "import"`, Description: "Search only Python files for 'import'"},
				{Name: "show context", Cmd: `rg -C 3 "error"`, Description: "Show 3 lines around each match for context"},
				{Name: "count matches", Cmd: `rg -c "TODO"`, Description: "Count matches per file"},
				{Name: "install", Cmd: "brew install ripgrep", Description: "Install ripgrep via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "fzf", Description: "Fuzzy finder — search anything interactively", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "find a file", Cmd: "fzf", Description: "Fuzzy search through all files, pick one", CmdGroup: "Finding things"},
				{Name: "open in editor", Cmd: "micro $(fzf)", Description: "Fuzzy-find a file and open it in micro", CmdGroup: "Finding things"},
				{Name: "search history", Cmd: "history | fzf", Description: "Fuzzy search your command history", CmdGroup: "Finding things"},
				{Name: "preview files", Cmd: "fzf --preview 'bat --color=always {}'", Description: "Fuzzy search with live file preview (needs bat)", CmdGroup: "Power combos"},
				{Name: "find + ripgrep", Cmd: `rg --files | fzf`, Description: "Search file names interactively", CmdGroup: "Power combos"},
				{Name: "install", Cmd: "brew install fzf", Description: "Install fzf via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "zoxide", Description: "Better cd — remembers your favorite directories", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "jump to directory", Cmd: "z projects", Description: "Jump to the most-used directory matching 'projects'"},
				{Name: "interactive pick", Cmd: "zi", Description: "Fuzzy search through all remembered directories"},
				{Name: "install", Cmd: "brew install zoxide", Description: "Install zoxide via Homebrew"},
				{Name: "set up shell", Cmd: `echo 'eval "$(zoxide init zsh)"' >> ~/.zshrc`, Description: "Add zoxide to your shell (run once)"},
			},
		},
		{
			Tool: Tool{Name: "btop", Description: "Better top — beautiful system monitor", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "launch monitor", Cmd: "btop", Description: "Open the system monitor (CPU, RAM, disk, network)"},
				{Name: "quit", Cmd: "q", Description: "Exit btop"},
				{Name: "install", Cmd: "brew install btop", Description: "Install btop via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "lazygit", Description: "Better git — visual interface for git", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "launch", Cmd: "lazygit", Description: "Open the visual git interface in any git repo"},
				{Name: "stage files", Cmd: "Space", Description: "Toggle staging a file (inside lazygit)"},
				{Name: "commit", Cmd: "c", Description: "Start typing a commit message (inside lazygit)"},
				{Name: "push", Cmd: "P", Description: "Push commits to remote (inside lazygit)"},
				{Name: "pull", Cmd: "p", Description: "Pull from remote (inside lazygit)"},
				{Name: "quit", Cmd: "q", Description: "Exit lazygit"},
				{Name: "install", Cmd: "brew install lazygit", Description: "Install lazygit via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "yazi", Description: "Better file browser — fast visual file manager", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "launch", Cmd: "yazi", Description: "Open the visual file browser"},
				{Name: "navigate", Cmd: "↑↓ and Enter", Description: "Browse directories and open files"},
				{Name: "preview files", Cmd: "(automatic)", Description: "Files preview on the right as you browse"},
				{Name: "copy file", Cmd: "y then p", Description: "Yank (copy) then paste a file"},
				{Name: "delete file", Cmd: "d", Description: "Move file to trash", SafetyWarning: "Moves to trash (recoverable)."},
				{Name: "quit", Cmd: "q", Description: "Exit yazi"},
				{Name: "install", Cmd: "brew install yazi", Description: "Install yazi via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "dust", Description: "Better du — visual disk usage", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "see what's using space", Cmd: "dust", Description: "Show what's taking up disk space with a visual bar chart"},
				{Name: "check a folder", Cmd: "dust ~/Downloads", Description: "See disk usage for a specific directory"},
				{Name: "install", Cmd: "brew install dust", Description: "Install dust via Homebrew"},
			},
		},
		{
			Tool: Tool{Name: "atuin", Description: "Better history — sync and search shell history", CategoryID: catIDs["Better Alternatives"], Source: "starter"},
			Commands: []Command{
				{Name: "search history", Cmd: "Ctrl-r (after setup)", Description: "Interactive fuzzy search through all your past commands"},
				{Name: "stats", Cmd: "atuin stats", Description: "See your most-used commands and patterns"},
				{Name: "install", Cmd: "brew install atuin", Description: "Install atuin via Homebrew"},
				{Name: "set up shell", Cmd: `echo 'eval "$(atuin init zsh)"' >> ~/.zshrc`, Description: "Add atuin to your shell (run once)"},
			},
		},
	}

	for _, s := range starters {
		if err := d.InsertTool(s.Tool, s.Commands); err != nil {
			// Skip if already exists (e.g., re-running seed)
			continue
		}
	}

	return nil
}
