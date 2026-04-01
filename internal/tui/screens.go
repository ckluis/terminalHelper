package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// Miller column navigation

func (m Model) updateHome(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "esc":
		if m.activeCol > 0 {
			m.activeCol--
		} else {
			return m, tea.Quit
		}

	case "left", "h":
		if m.activeCol > 0 {
			m.activeCol--
		}
	case "right", "l", "enter":
		if m.activeCol < 2 {
			m.activeCol++
			if m.activeCol == 1 && len(m.tools) == 0 && len(m.categories) > 0 {
				return m, m.loadToolsCmd(m.categories[m.catCursor].ID)
			}
			if m.activeCol == 2 && len(m.commands) == 0 && len(m.tools) > 0 {
				return m, m.loadCommandsCmd(m.tools[m.toolCursor].ID)
			}
		}
	case "tab":
		m.activeCol = (m.activeCol + 1) % 3

	case "up", "k":
		switch m.activeCol {
		case 0:
			if m.catCursor > 0 {
				m.catCursor--
				m.currentCategory = m.categories[m.catCursor]
				m.toolCursor = 0
				m.cmdCursor = 0
				return m, m.loadToolsCmd(m.currentCategory.ID)
			}
		case 1:
			if m.toolCursor > 0 {
				m.toolCursor--
				m.currentTool = m.tools[m.toolCursor]
				m.cmdCursor = 0
				return m, m.loadCommandsCmd(m.currentTool.ID)
			}
		case 2:
			if m.cmdCursor > 0 {
				m.cmdCursor--
			}
		}
	case "down", "j":
		switch m.activeCol {
		case 0:
			if m.catCursor < len(m.categories)-1 {
				m.catCursor++
				m.currentCategory = m.categories[m.catCursor]
				m.toolCursor = 0
				m.cmdCursor = 0
				return m, m.loadToolsCmd(m.currentCategory.ID)
			}
		case 1:
			if m.toolCursor < len(m.tools)-1 {
				m.toolCursor++
				m.currentTool = m.tools[m.toolCursor]
				m.cmdCursor = 0
				return m, m.loadCommandsCmd(m.currentTool.ID)
			}
		case 2:
			if m.cmdCursor < len(m.commands)-1 {
				m.cmdCursor++
			}
		}
	case "g":
		switch m.activeCol {
		case 0:
			if m.catCursor != 0 && len(m.categories) > 0 {
				m.catCursor = 0
				m.currentCategory = m.categories[0]
				m.toolCursor = 0
				m.cmdCursor = 0
				return m, m.loadToolsCmd(m.currentCategory.ID)
			}
		case 1:
			if m.toolCursor != 0 && len(m.tools) > 0 {
				m.toolCursor = 0
				m.currentTool = m.tools[0]
				m.cmdCursor = 0
				return m, m.loadCommandsCmd(m.currentTool.ID)
			}
		case 2:
			m.cmdCursor = 0
		}
	case "G":
		switch m.activeCol {
		case 0:
			if len(m.categories) > 0 {
				m.catCursor = len(m.categories) - 1
				m.currentCategory = m.categories[m.catCursor]
				m.toolCursor = 0
				m.cmdCursor = 0
				return m, m.loadToolsCmd(m.currentCategory.ID)
			}
		case 1:
			if len(m.tools) > 0 {
				m.toolCursor = len(m.tools) - 1
				m.currentTool = m.tools[m.toolCursor]
				m.cmdCursor = 0
				return m, m.loadCommandsCmd(m.currentTool.ID)
			}
		case 2:
			if len(m.commands) > 0 {
				m.cmdCursor = len(m.commands) - 1
			}
		}

	// Actions (commands column only)
	case "c":
		if m.activeCol == 2 && len(m.commands) > 0 {
			cmd := m.commands[m.cmdCursor]
			copyToClipboard(cmd.Cmd)
			if cmd.SafetyWarning != "" {
				m.statusText = fmt.Sprintf("⚠ Copied: %s", cmd.Cmd)
			} else {
				m.statusText = fmt.Sprintf("Copied: %s", cmd.Cmd)
			}
			m.statusTick = 3
			return m, tickStatus()
		}
	case "r":
		if m.activeCol == 2 && len(m.commands) > 0 {
			cmd := m.commands[m.cmdCursor]
			runInNewTerminal(cmd.Cmd)
			m.statusText = fmt.Sprintf("Opened in terminal: %s", runeTruncate(cmd.Cmd, 40))
			m.statusTick = 3
			return m, tickStatus()
		}
	case "x":
		if m.activeCol == 2 && len(m.commands) > 0 {
			m.ExitCommand = m.commands[m.cmdCursor].Cmd
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) loadToolsCmd(categoryID int64) tea.Cmd {
	database := m.db
	return func() tea.Msg {
		tools, _ := database.GetToolsByCategory(categoryID)
		return toolsMsg(tools)
	}
}

func (m Model) loadCommandsCmd(toolID int64) tea.Cmd {
	database := m.db
	return func() tea.Msg {
		cmds, _ := database.GetCommands(toolID)
		return commandsMsg(cmds)
	}
}

// Ask screen

func (m Model) updateAsk(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		if m.askLoading {
			return m, nil
		}
		m.screen = screenHome
		m.askInput.Reset()
		return m, nil
	case "enter":
		if m.askResult != nil && !m.askSaved {
			catID, _ := m.db.GetOrCreateCategory("My Answers", 99)
			err := m.db.SaveAskResult(*m.askResult, catID)
			if err == nil {
				m.askSaved = true
				m.statusText = fmt.Sprintf("Saved %s to library!", m.askResult.ToolName)
				m.statusTick = 3
				database := m.db
				return m, tea.Batch(tickStatus(), func() tea.Msg {
					cats, _ := database.GetCategories()
					return categoriesMsg(cats)
				})
			}
			return m, nil
		}
		if m.askInput.Value() == "" || m.askLoading {
			return m, nil
		}
		question := m.askInput.Value()
		m.askLoading = true
		m.askResult = nil
		m.askErr = nil
		m.askSaved = false
		return m, tea.Batch(
			m.askSpinner.Tick,
			func() tea.Msg {
				result, err := m.asker.Ask(question)
				return askResultMsg{result: result, err: err}
			},
		)
	case "c":
		if m.askResult != nil && m.cmdCursor < len(m.askResult.AnswerCommands) {
			cmd := m.askResult.AnswerCommands[m.cmdCursor]
			copyToClipboard(cmd.Command)
			m.statusText = fmt.Sprintf("Copied: %s", cmd.Command)
			m.statusTick = 3
			return m, tickStatus()
		}
	case "r":
		if m.askResult != nil && m.cmdCursor < len(m.askResult.AnswerCommands) {
			cmd := m.askResult.AnswerCommands[m.cmdCursor]
			runInNewTerminal(cmd.Command)
			m.statusText = fmt.Sprintf("Opened in terminal: %s", runeTruncate(cmd.Command, 40))
			m.statusTick = 3
			return m, tickStatus()
		}
	case "x":
		if m.askResult != nil && m.cmdCursor < len(m.askResult.AnswerCommands) {
			m.ExitCommand = m.askResult.AnswerCommands[m.cmdCursor].Command
			return m, tea.Quit
		}
	case "up", "k":
		if m.askResult != nil && m.cmdCursor > 0 {
			m.cmdCursor--
		}
	case "down", "j":
		if m.askResult != nil && m.cmdCursor < len(m.askResult.AnswerCommands)-1 {
			m.cmdCursor++
		}
	default:
		if !m.askLoading && m.askResult == nil {
			var cmd tea.Cmd
			m.askInput, cmd = m.askInput.Update(msg)
			return m, cmd
		}
	}
	return m, nil
}

// Discover screen — browse 2600+ tools from terminaltrove + awesome-cli-apps

type discoverAddedMsg struct {
	name string
	err  error
}

func (m Model) updateDiscover(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.discoverAdding {
		if msg.String() == "esc" {
			return m, nil
		}
		return m, nil
	}

	switch msg.String() {
	case "esc":
		if m.discoverMode == 1 {
			// Back to categories
			m.discoverMode = 0
			m.discoverCursor = 0
			m.discoverQuery = ""
			return m, nil
		}
		if m.discoverMode == 2 && m.discoverQuery != "" {
			// Clear search
			m.discoverQuery = ""
			m.discoverMode = 0
			m.discoverCursor = 0
			return m, nil
		}
		m.screen = screenHome
		return m, nil

	case "up", "k":
		if m.discoverCursor > 0 {
			m.discoverCursor--
		}
	case "down", "j":
		maxIdx := 0
		if m.discoverMode == 0 {
			maxIdx = len(m.discoverCats) - 1
		} else {
			maxIdx = len(m.discoverResults) - 1
		}
		if m.discoverCursor < maxIdx {
			m.discoverCursor++
		}
	case "g":
		m.discoverCursor = 0
	case "G":
		if m.discoverMode == 0 && len(m.discoverCats) > 0 {
			m.discoverCursor = len(m.discoverCats) - 1
		} else if len(m.discoverResults) > 0 {
			m.discoverCursor = len(m.discoverResults) - 1
		}

	case "enter":
		if m.discoverMode == 0 && len(m.discoverCats) > 0 {
			// Drill into category
			cat := m.discoverCats[m.discoverCursor]
			m.discoverCatName = cat.Name
			m.discoverResults = filterCatalogByCategory(cat.Name)
			m.discoverMode = 1
			m.discoverCursor = 0
			return m, nil
		}
		if (m.discoverMode == 1 || m.discoverMode == 2) && len(m.discoverResults) > 0 {
			// Add tool via Claude
			tool := m.discoverResults[m.discoverCursor]
			m.discoverAdding = true
			m.statusText = fmt.Sprintf("Adding %s via Claude...", tool.Name)
			m.statusTick = 60
			asker := m.asker
			database := m.db
			return m, tea.Batch(tickStatus(), func() tea.Msg {
				result, err := asker.Ask(fmt.Sprintf("Document the CLI tool: %s. %s", tool.Name, tool.Desc))
				if err != nil {
					return discoverAddedMsg{name: tool.Name, err: err}
				}
				catID, _ := database.GetOrCreateCategory("Discovered", 14)
				err = database.SaveAskResult(*result, catID)
				return discoverAddedMsg{name: tool.Name, err: err}
			})
		}

	case "backspace":
		if len(m.discoverQuery) > 0 {
			runes := []rune(m.discoverQuery)
			m.discoverQuery = string(runes[:len(runes)-1])
			if m.discoverQuery == "" {
				m.discoverMode = 0
				m.discoverCursor = 0
			} else {
				m.discoverResults = filterCatalog(m.discoverQuery)
				m.discoverMode = 2
				m.discoverCursor = 0
			}
		}

	default:
		if len(msg.String()) == 1 {
			ch := msg.String()[0]
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
				(ch >= '0' && ch <= '9') || ch == '-' || ch == ' ' || ch == '.' {
				m.discoverQuery += msg.String()
				m.discoverResults = filterCatalog(m.discoverQuery)
				m.discoverMode = 2
				m.discoverCursor = 0
			}
		}
	}
	return m, nil
}
