package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/clank/th/internal/claude"
	"github.com/clank/th/internal/db"
)

type screen int

const (
	screenHome screen = iota
	screenAsk
	screenHelp
	screenDiscover
)

// Colors
var (
	purple      = lipgloss.Color("99")
	pink        = lipgloss.Color("212")
	cyan        = lipgloss.Color("86")
	green       = lipgloss.Color("78")
	yellow      = lipgloss.Color("220")
	red         = lipgloss.Color("196")
	dimWhite    = lipgloss.Color("245")
	brightWhite = lipgloss.Color("255")
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(purple)
	logoStyle  = lipgloss.NewStyle().Bold(true).Foreground(pink)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(brightWhite).
			Background(lipgloss.Color("57"))

	semiActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(brightWhite)

	dimStyle  = lipgloss.NewStyle().Foreground(dimWhite)
	cmdStyle  = lipgloss.NewStyle().Foreground(green)
	descStyle = lipgloss.NewStyle().Foreground(dimWhite)

	warningStyle = lipgloss.NewStyle().Foreground(red).Bold(true)
	successStyle = lipgloss.NewStyle().Foreground(green).Bold(true)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("0")).
			Background(purple).
			Padding(0, 1)

	groupStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(cyan)

	activeKeyStyle  = lipgloss.NewStyle().Foreground(yellow).Bold(true)
	breadcrumbStyle = lipgloss.NewStyle().Foreground(dimWhite)
	separatorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("237"))
)

type statusMsg struct {
	text    string
	seconds int
}

type askResultMsg struct {
	result *db.AskResult
	err    error
}

type Model struct {
	db     *db.DB
	asker  claude.Asker
	screen screen
	width  int
	height int

	// Miller columns
	activeCol       int // 0=categories, 1=tools, 2=commands
	categories      []db.Category
	catCursor       int
	tools           []db.Tool
	toolCursor      int
	currentCategory db.Category
	currentTool     db.Tool
	commands        []db.Command // stored in visual order: install, config, daily
	cmdSections     []cmdSection // section header positions
	cmdCursor       int

	// Ask screen
	askInput   textinput.Model
	askSpinner spinner.Model
	askLoading bool
	askResult  *db.AskResult
	askErr     error
	askSaved   bool

	// Status bar
	statusText string
	statusTick int

	// Help overlay
	showHelp bool

	// Discover screen
	discoverMode    int // 0=categories, 1=tools in category, 2=search results
	discoverQuery   string
	discoverResults []CatalogEntry
	discoverCats    []CatalogCategory
	discoverCatName string
	discoverCursor  int
	discoverAdding  bool

	// Output command on exit
	ExitCommand string
}

// cmdSection marks where a section header should appear in the commands list
type cmdSection struct {
	Title    string
	StartIdx int // index in m.commands where this section starts
}

func NewModel(database *db.DB, asker claude.Asker) Model {
	ti := textinput.New()
	ti.Placeholder = "Ask anything about the terminal..."
	ti.CharLimit = 256

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return Model{
		db:         database,
		asker:      asker,
		screen:     screenHome,
		askInput:   ti,
		askSpinner: sp,
	}
}

func (m Model) Init() tea.Cmd {
	database := m.db
	return tea.Batch(
		func() tea.Msg {
			cats, err := database.GetCategories()
			if err != nil {
				return categoriesMsg(nil)
			}
			return categoriesMsg(cats)
		},
		m.askSpinner.Tick,
	)
}

type categoriesMsg []db.Category
type toolsMsg []db.Tool
type commandsMsg []db.Command

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case categoriesMsg:
		m.categories = []db.Category(msg)
		m.catCursor = 0
		for i, cat := range m.categories {
			if cat.ToolCount > 0 {
				m.catCursor = i
				break
			}
		}
		if len(m.categories) > 0 {
			m.currentCategory = m.categories[m.catCursor]
			return m, m.loadToolsCmd(m.currentCategory.ID)
		}
		return m, nil

	case toolsMsg:
		m.tools = []db.Tool(msg)
		m.toolCursor = 0
		if len(m.tools) > 0 {
			m.currentTool = m.tools[0]
			return m, m.loadCommandsCmd(m.currentTool.ID)
		}
		m.commands = nil
		m.cmdSections = nil
		m.currentTool = db.Tool{}
		return m, nil

	case commandsMsg:
		raw := []db.Command(msg)
		m.commands, m.cmdSections = classifyCommands(raw)
		m.cmdCursor = 0
		return m, nil

	case discoverAddedMsg:
		m.discoverAdding = false
		if msg.err != nil {
			m.statusText = fmt.Sprintf("Failed to add %s: %s", msg.name, msg.err.Error())
		} else {
			m.statusText = fmt.Sprintf("Added %s to library!", msg.name)
		}
		m.statusTick = 5
		return m, tickStatus()

	case askResultMsg:
		m.askLoading = false
		m.askResult = msg.result
		m.askErr = msg.err
		return m, nil

	case statusMsg:
		m.statusText = msg.text
		m.statusTick = msg.seconds
		return m, tickStatus()

	case statusTickMsg:
		if m.statusTick > 0 {
			m.statusTick--
			if m.statusTick == 0 {
				m.statusText = ""
			} else {
				return m, tickStatus()
			}
		}
		return m, nil

	case spinner.TickMsg:
		if m.askLoading {
			var cmd tea.Cmd
			m.askSpinner, cmd = m.askSpinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case tea.KeyMsg:
		if m.showHelp {
			m.showHelp = false
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "?":
			m.showHelp = true
			return m, nil
		case "ctrl+a":
			m.screen = screenAsk
			m.askInput.Focus()
			m.askResult = nil
			m.askErr = nil
			m.askSaved = false
			m.cmdCursor = 0
			return m, textinput.Blink
		case "d":
			if m.screen == screenHome {
				m.screen = screenDiscover
				m.discoverMode = 0 // start on categories
				m.discoverQuery = ""
				m.discoverCats = catalogCategories
				m.discoverResults = nil
				m.discoverCursor = 0
				m.discoverAdding = false
				return m, nil
			}
		}

		switch m.screen {
		case screenHome:
			return m.updateHome(msg)
		case screenAsk:
			return m.updateAsk(msg)
		case screenDiscover:
			return m.updateDiscover(msg)
		}
	}

	return m, nil
}

type statusTickMsg struct{}

func tickStatus() tea.Cmd {
	return tea.Tick(time.Second, func(_ time.Time) tea.Msg {
		return statusTickMsg{}
	})
}

// classifyCommands reorders commands into visual order: Install, Configure, Daily Use.
// Returns the reordered list and section header positions.
func classifyCommands(cmds []db.Command) ([]db.Command, []cmdSection) {
	var install, config, daily []db.Command

	for _, cmd := range cmds {
		ln := strings.ToLower(cmd.Name)
		lc := strings.ToLower(cmd.Cmd)

		isInstall := strings.Contains(ln, "install") ||
			strings.Contains(lc, "brew install") ||
			strings.Contains(lc, "apt install") ||
			(strings.Contains(lc, "curl") && strings.Contains(lc, "bash"))

		isConfig := strings.Contains(ln, "set up") ||
			strings.Contains(ln, "setup") ||
			strings.Contains(ln, "default") ||
			strings.Contains(ln, "config") ||
			strings.Contains(ln, "permanent") ||
			strings.Contains(lc, "export ") ||
			strings.Contains(lc, "eval ") ||
			strings.Contains(lc, ".zshrc") ||
			strings.Contains(lc, ".bashrc")

		if isInstall {
			install = append(install, cmd)
		} else if isConfig {
			config = append(config, cmd)
		} else {
			daily = append(daily, cmd)
		}
	}

	var ordered []db.Command
	var sections []cmdSection

	if len(install) > 0 {
		sections = append(sections, cmdSection{Title: "Install", StartIdx: len(ordered)})
		ordered = append(ordered, install...)
	}
	if len(config) > 0 {
		sections = append(sections, cmdSection{Title: "Configure", StartIdx: len(ordered)})
		ordered = append(ordered, config...)
	}
	if len(daily) > 0 {
		sections = append(sections, cmdSection{Title: "Daily Use", StartIdx: len(ordered)})
		ordered = append(ordered, daily...)
	}

	return ordered, sections
}
