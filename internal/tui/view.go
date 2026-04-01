package tui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	w := m.width
	if w == 0 {
		w = 80
	}
	h := m.height
	if h == 0 {
		h = 24
	}
	if m.showHelp {
		return m.viewHelp()
	}
	switch m.screen {
	case screenHome:
		return m.viewMiller(w, h)
	case screenAsk:
		return m.viewAsk(w, h)
	case screenDiscover:
		return m.viewDiscover(w, h)
	}
	return ""
}

// ── Miller Columns ──────────────────────────────────────────

func (m Model) viewMiller(w, h int) string {
	var s strings.Builder

	col1W := m.calcCategoryWidth() + 2
	col2W := m.calcToolWidth() + 2
	col3W := w - col1W - col2W - 4
	if col3W < 24 {
		col3W = 24
	}

	sep := separatorStyle.Render("│")

	// Header row
	s.WriteString(fmt.Sprintf(" %s%s%s%s%s\n",
		colHeader("Categories", col1W, m.activeCol == 0),
		sep,
		colHeader("Tools", col2W, m.activeCol == 1),
		sep,
		colHeader("Commands", col3W, m.activeCol == 2)))

	// Top border
	s.WriteString(borderRow(col1W, col2W, col3W))

	// Column content
	col1 := m.buildCol1(col1W)
	col2 := m.buildCol2(col2W)
	col3 := m.buildCol3(col3W)

	rows := h - 4
	if rows < 3 {
		rows = 3
	}

	blank1 := strings.Repeat(" ", col1W)
	blank2 := strings.Repeat(" ", col2W)
	blank3 := strings.Repeat(" ", col3W)
	for len(col1) < rows {
		col1 = append(col1, blank1)
	}
	for len(col2) < rows {
		col2 = append(col2, blank2)
	}
	for len(col3) < rows {
		col3 = append(col3, blank3)
	}

	for i := 0; i < rows; i++ {
		s.WriteString(fmt.Sprintf(" %s%s%s%s%s\n", col1[i], sep, col2[i], sep, col3[i]))
	}

	// Bottom border
	s.WriteString(borderRow(col1W, col2W, col3W))

	// Status / hints
	if m.statusText != "" {
		s.WriteString(" " + statusStyle.Render(m.statusText))
	} else {
		s.WriteString(" " + hints([][]string{
			{"←→", "columns"}, {"↑↓", "nav"}, {"c", "copy"}, {"r", "run"},
			{"d", "discover"}, {"Ctrl-A", "ask"}, {"?", "help"}, {"q", "quit"},
		}))
	}

	return s.String()
}

func borderRow(c1, c2, c3 int) string {
	return fmt.Sprintf(" %s%s%s%s%s\n",
		separatorStyle.Render(strings.Repeat("─", c1)),
		separatorStyle.Render("┼"),
		separatorStyle.Render(strings.Repeat("─", c2)),
		separatorStyle.Render("┼"),
		separatorStyle.Render(strings.Repeat("─", c3)))
}

func colHeader(title string, w int, active bool) string {
	padded := rpad(title, w-1)
	if active {
		return " " + titleStyle.Render(padded)
	}
	return " " + dimStyle.Render(padded)
}

// ── Column widths ───────────────────────────────────────────

func (m Model) calcCategoryWidth() int {
	w := 10
	for _, c := range m.categories {
		if len(c.Name) > w {
			w = len(c.Name)
		}
	}
	return w
}

func (m Model) calcToolWidth() int {
	w := 6
	for _, t := range m.tools {
		if len(t.Name) > w {
			w = len(t.Name)
		}
	}
	return w
}

// ── Column 1: Categories ────────────────────────────────────

func (m Model) buildCol1(w int) []string {
	var lines []string
	for i, cat := range m.categories {
		name := rpad(runeTruncate(cat.Name, w-1), w-1)
		if i == m.catCursor && m.activeCol == 0 {
			lines = append(lines, fixW(selectedStyle.Render(" "+name), w))
		} else if i == m.catCursor {
			lines = append(lines, fixW(semiActiveStyle.Render(" "+name), w))
		} else {
			lines = append(lines, fixW(" "+name, w))
		}
	}
	return lines
}

// ── Column 2: Tools ─────────────────────────────────────────

func (m Model) buildCol2(w int) []string {
	var lines []string
	for i, tool := range m.tools {
		name := rpad(runeTruncate(tool.Name, w-1), w-1)
		if i == m.toolCursor && m.activeCol == 1 {
			lines = append(lines, fixW(selectedStyle.Render(" "+name), w))
		} else if i == m.toolCursor {
			lines = append(lines, fixW(semiActiveStyle.Render(" "+name), w))
		} else {
			lines = append(lines, fixW(" "+cmdStyle.Render(runeTruncate(tool.Name, w-1))+strings.Repeat(" ", max(0, w-1-len(tool.Name))), w))
		}
	}

	// "See more" link showing how many additional tools exist in the catalog for this category
	if m.currentCategory.Name != "" && m.currentCategory.Name != "My Answers" && m.currentCategory.Name != "Getting Started" {
		extra := countCatalogForCategory(m.currentCategory.Name)
		if extra > 0 {
			lines = append(lines, fixW("", w))
			label := fmt.Sprintf(" +%d more (d)", extra)
			lines = append(lines, fixW(dimStyle.Render(label), w))
		}
	}

	return lines
}

// ── Column 3: Commands (grouped) ────────────────────────────

func (m Model) buildCol3(w int) []string {
	var lines []string
	if len(m.commands) == 0 {
		return lines
	}

	// Tool description
	lines = append(lines, fixW(" "+descStyle.Render(runeTruncate(m.currentTool.Description, w-2)), w))
	lines = append(lines, fixW("", w))

	nameW := w*2/5
	if nameW < 8 {
		nameW = 8
	}
	cmdW := w - nameW - 4

	for i, cmd := range m.commands {
		// Check if we need a section header before this command
		for _, sec := range m.cmdSections {
			if sec.StartIdx == i {
				if i > 0 {
					lines = append(lines, fixW("", w)) // blank line between sections
				}
				lines = append(lines, fixW(" "+groupStyle.Render(sec.Title), w))
				lines = append(lines, fixW(" "+separatorStyle.Render(strings.Repeat("─", len(sec.Title)+1)), w))
				break
			}
		}

		// Render the command line
		warning := ""
		if cmd.SafetyWarning != "" {
			warning = " " + warningStyle.Render("⚠")
		}

		// Pad plain text FIRST, then style. Never use %-*s with styled strings.
		namePadded := rpad(runeTruncate(cmd.Name, nameW), nameW)
		cmdTrunc := runeTruncate(cmd.Cmd, cmdW)

		if i == m.cmdCursor && m.activeCol == 2 {
			// Active: blue highlight on the full line
			plain := "  " + namePadded + " " + cmdTrunc
			lines = append(lines, fixW(selectedStyle.Render(rpad(plain, w-1))+warning, w))
			// Detail below
			if cmd.Description != "" {
				lines = append(lines, fixW("   "+descStyle.Render(runeTruncate(cmd.Description, w-4)), w))
			}
			if cmd.SafetyWarning != "" {
				lines = append(lines, fixW("   "+warningStyle.Render(runeTruncate("⚠ "+cmd.SafetyWarning, w-4)), w))
			}
		} else if i == m.cmdCursor {
			// Semi-active: white bold, same alignment
			plain := "  " + namePadded + " " + cmdTrunc
			lines = append(lines, fixW(semiActiveStyle.Render(rpad(plain, w-1))+warning, w))
		} else {
			// Normal: dim name, green command
			line := "  " + dimStyle.Render(namePadded) + " " + cmdStyle.Render(cmdTrunc) + warning
			lines = append(lines, fixW(line, w))
		}
	}
	return lines
}

// ── Ask Mode ────────────────────────────────────────────────

func (m Model) viewAsk(w, h int) string {
	var s strings.Builder

	s.WriteString(fmt.Sprintf(" %s %s %s\n",
		logoStyle.Render("⌁ th"),
		breadcrumbStyle.Render("›"),
		titleStyle.Render("Ask Claude")))
	s.WriteString(" " + separatorStyle.Render(strings.Repeat("─", w-2)) + "\n\n")

	if !m.asker.IsAvailable() {
		s.WriteString("  " + warningStyle.Render("Claude Code not found.") + "\n\n")
		s.WriteString("  Install Claude Code to enable Ask mode.\n\n")
		s.WriteString("  " + hints([][]string{{"Esc", "back"}}))
		return s.String()
	}

	if m.askLoading {
		s.WriteString(fmt.Sprintf("  Ask: %s\n\n", dimStyle.Render(m.askInput.Value())))
		s.WriteString(fmt.Sprintf("  %s %s\n", m.askSpinner.View(), dimStyle.Render("Asking Claude...")))
	} else if m.askResult != nil {
		s.WriteString(fmt.Sprintf("  %s %s\n\n",
			titleStyle.Render(m.askResult.ToolName),
			descStyle.Render(m.askResult.Description)))
		for i, cmd := range m.askResult.AnswerCommands {
			namePad := rpad(runeTruncate(cmd.Name, 22), 22)
			if i == m.cmdCursor {
				plain := "  " + namePad + " " + cmd.Command
				s.WriteString(selectedStyle.Render(plain) + "\n")
			} else {
				s.WriteString("  " + dimStyle.Render(namePad) + " " + cmdStyle.Render(cmd.Command) + "\n")
			}
		}
		if len(m.askResult.RelatedTools) > 0 {
			s.WriteString(fmt.Sprintf("\n  %s %s\n",
				dimStyle.Render("Related:"),
				cmdStyle.Render(strings.Join(m.askResult.RelatedTools, ", "))))
		}
		s.WriteString("\n")
		if m.askSaved {
			s.WriteString("  " + successStyle.Render("✓ Saved to library!") + "\n")
		} else {
			s.WriteString("  Press " + activeKeyStyle.Render("Enter") + dimStyle.Render(" to save") + "\n")
		}
	} else if m.askErr != nil {
		s.WriteString("  " + warningStyle.Render(fmt.Sprintf("Error: %s", m.askErr.Error())) + "\n\n")
		s.WriteString("  Press " + activeKeyStyle.Render("Esc") + dimStyle.Render(" to go back.") + "\n")
	} else {
		s.WriteString(fmt.Sprintf("  Ask: %s\n\n", m.askInput.View()))
		s.WriteString("  " + dimStyle.Render("Example: ") + cmdStyle.Render("how do I find large files?") + "\n")
	}

	for i := 12; i < h-2; i++ {
		s.WriteString("\n")
	}
	s.WriteString(" " + separatorStyle.Render(strings.Repeat("─", w-2)) + "\n")
	if m.statusText != "" {
		s.WriteString(" " + statusStyle.Render(m.statusText))
	} else if m.askResult != nil {
		s.WriteString(" " + hints([][]string{{"↑↓", "nav"}, {"c", "copy"}, {"r", "run"}, {"Enter", "save"}, {"Esc", "back"}}))
	} else {
		s.WriteString(" " + hints([][]string{{"Enter", "ask"}, {"Esc", "back"}}))
	}
	return s.String()
}

// ── Discover ────────────────────────────────────────────────

func (m Model) viewDiscover(w, h int) string {
	var s strings.Builder

	// Header
	breadcrumb := titleStyle.Render("Discover")
	if m.discoverMode == 1 {
		breadcrumb = dimStyle.Render("Discover") + breadcrumbStyle.Render(" › ") + titleStyle.Render(m.discoverCatName)
	}
	s.WriteString(fmt.Sprintf(" %s %s %s  %s\n",
		logoStyle.Render("⌁ th"),
		breadcrumbStyle.Render("›"),
		breadcrumb,
		dimStyle.Render(fmt.Sprintf("%d tools", len(catalog)))))

	// Search
	queryDisplay := m.discoverQuery
	if queryDisplay == "" {
		queryDisplay = dimStyle.Render("type to search...")
	}
	s.WriteString(fmt.Sprintf(" Search: %s\n", queryDisplay))
	s.WriteString(" " + separatorStyle.Render(strings.Repeat("─", w-2)) + "\n")

	rows := h - 5
	if rows < 3 {
		rows = 3
	}

	if m.discoverMode == 0 {
		// Category list
		start := 0
		if m.discoverCursor >= rows {
			start = m.discoverCursor - rows + 1
		}
		count := 0
		for i := start; i < len(m.discoverCats) && count < rows; i++ {
			cat := m.discoverCats[i]
			name := rpad(runeTruncate(cat.Name, 24), 24)
			countStr := dimStyle.Render(fmt.Sprintf("%d tools", cat.Count))
			if i == m.discoverCursor {
				plain := " " + rpad(cat.Name, 24) + fmt.Sprintf(" %d tools", cat.Count)
				s.WriteString(fixW(selectedStyle.Render(rpad(plain, w-1)), w) + "\n")
			} else {
				s.WriteString(fixW(" "+name+" "+countStr, w) + "\n")
			}
			count++
		}
		for i := count; i < rows; i++ {
			s.WriteString(strings.Repeat(" ", w) + "\n")
		}
	} else {
		// Tool list (in category or search results)
		results := m.discoverResults
		start := 0
		if m.discoverCursor >= rows {
			start = m.discoverCursor - rows + 1
		}
		nameW := 22
		descW := w - nameW - 4
		count := 0
		for i := start; i < len(results) && count < rows; i++ {
			entry := results[i]
			name := rpad(runeTruncate(entry.Name, nameW), nameW)
			desc := runeTruncate(entry.Desc, descW)
			if i == m.discoverCursor {
				plain := " " + name + " " + desc
				s.WriteString(fixW(selectedStyle.Render(rpad(plain, w-1)), w) + "\n")
			} else {
				s.WriteString(fixW(" "+cmdStyle.Render(rpad(runeTruncate(entry.Name, nameW), nameW))+" "+dimStyle.Render(desc), w) + "\n")
			}
			count++
		}
		for i := count; i < rows; i++ {
			s.WriteString(strings.Repeat(" ", w) + "\n")
		}
	}

	// Bottom
	s.WriteString(" " + separatorStyle.Render(strings.Repeat("─", w-2)) + "\n")
	if m.statusText != "" {
		s.WriteString(" " + statusStyle.Render(m.statusText))
	} else if m.discoverMode == 0 {
		s.WriteString(" " + dimStyle.Render(fmt.Sprintf("%d categories", len(m.discoverCats))) + "  " + hints([][]string{
			{"↑↓", "nav"}, {"Enter", "browse"}, {"type", "search"}, {"Esc", "back"},
		}))
	} else {
		s.WriteString(" " + dimStyle.Render(fmt.Sprintf("%d tools", len(m.discoverResults))) + "  " + hints([][]string{
			{"↑↓", "nav"}, {"Enter", "add via Claude"}, {"Esc", "back"},
		}))
	}

	return s.String()
}

// ── Help ────────────────────────────────────────────────────

func (m Model) viewHelp() string {
	var s strings.Builder
	s.WriteString("\n")
	s.WriteString(titleStyle.Render("  th — Help") + "\n\n")
	s.WriteString("  " + activeKeyStyle.Render("←/→") + "  Switch columns\n")
	s.WriteString("  " + activeKeyStyle.Render("↑/↓") + "  Move up/down\n")
	s.WriteString("  " + activeKeyStyle.Render("c") + "    Copy command to clipboard\n")
	s.WriteString("  " + activeKeyStyle.Render("r") + "    Run in new terminal window\n")
	s.WriteString("  " + activeKeyStyle.Render("x") + "    Exit th, output command\n")
	s.WriteString("  " + activeKeyStyle.Render("d") + "    Discover 865 tools from terminaltrove.com\n")
	s.WriteString("  " + activeKeyStyle.Render("Ctrl-A") + " Ask Claude\n")
	s.WriteString("  " + activeKeyStyle.Render("?") + "    Toggle help\n")
	s.WriteString("  " + activeKeyStyle.Render("q") + "    Quit\n\n")
	s.WriteString(dimStyle.Render("  Press any key to close"))
	return s.String()
}

// ── Helpers ─────────────────────────────────────────────────

// runeTruncate truncates by visible rune count, not byte count.
func runeTruncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 3 {
		return string(runes[:n])
	}
	return string(runes[:n-3]) + "..."
}

// rpad right-pads a plain (unstyled) string with spaces to exactly w characters.
func rpad(s string, w int) string {
	if len(s) >= w {
		return s[:w]
	}
	return s + strings.Repeat(" ", w-len(s))
}

// fixW pads a styled string (containing ANSI escapes) to exactly w visible characters.
func fixW(s string, w int) string {
	v := visLen(s)
	if v >= w {
		return s
	}
	return s + strings.Repeat(" ", w-v)
}

// visLen returns visible character count, ignoring ANSI escape sequences.
func visLen(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		n++
	}
	return n
}

func hints(pairs [][]string) string {
	var parts []string
	for _, p := range pairs {
		parts = append(parts, activeKeyStyle.Render(p[0])+" "+dimStyle.Render(p[1]))
	}
	return strings.Join(parts, "  ")
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
