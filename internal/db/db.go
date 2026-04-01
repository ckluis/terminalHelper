package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

type Category struct {
	ID        int64
	Name      string
	SortOrder int
	ToolCount int // populated by queries, not stored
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

const schemaVersion = 1

const schemaSQL = `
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

CREATE TRIGGER IF NOT EXISTS tools_ai AFTER INSERT ON tools BEGIN
    INSERT INTO tools_fts(rowid, name, description, tags)
    VALUES (new.id, new.name, new.description, replace(replace(new.tags, '[', ''), ']', ''));
END;
CREATE TRIGGER IF NOT EXISTS tools_ad AFTER DELETE ON tools BEGIN
    INSERT INTO tools_fts(tools_fts, rowid, name, description, tags)
    VALUES ('delete', old.id, old.name, old.description, old.tags);
END;
CREATE TRIGGER IF NOT EXISTS tools_au AFTER UPDATE ON tools BEGIN
    INSERT INTO tools_fts(tools_fts, rowid, name, description, tags)
    VALUES ('delete', old.id, old.name, old.description, old.tags);
    INSERT INTO tools_fts(rowid, name, description, tags)
    VALUES (new.id, new.name, new.description, replace(replace(new.tags, '[', ''), ']', ''));
END;
CREATE TRIGGER IF NOT EXISTS commands_ai AFTER INSERT ON commands BEGIN
    INSERT INTO commands_fts(rowid, name, command, description)
    VALUES (new.id, new.name, new.command, new.description);
END;
CREATE TRIGGER IF NOT EXISTS commands_ad AFTER DELETE ON commands BEGIN
    INSERT INTO commands_fts(commands_fts, rowid, name, command, description)
    VALUES ('delete', old.id, old.name, old.command, old.description);
END;
CREATE TRIGGER IF NOT EXISTS commands_au AFTER UPDATE ON commands BEGIN
    INSERT INTO commands_fts(commands_fts, rowid, name, command, description)
    VALUES ('delete', old.id, old.name, old.command, old.description);
    INSERT INTO commands_fts(rowid, name, command, description)
    VALUES (new.id, new.name, new.command, new.description);
END;

CREATE TABLE IF NOT EXISTS schema_version (
    version INTEGER NOT NULL,
    applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS app_state (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
`

func DefaultDBPath() string {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".config")
	}
	return filepath.Join(configDir, "th", "th.db")
}

func Open(path string) (*DB, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}

	isNew := false
	if _, err := os.Stat(path); os.IsNotExist(err) {
		isNew = true
	}

	conn, err := sql.Open("sqlite", path+"?_pragma=journal_mode(wal)&_pragma=foreign_keys(on)")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	d := &DB{conn: conn}

	if isNew {
		if err := d.initSchema(); err != nil {
			conn.Close()
			return nil, fmt.Errorf("init schema: %w", err)
		}
	}

	return d, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) initSchema() error {
	if _, err := d.conn.Exec(schemaSQL); err != nil {
		return err
	}
	// Check if schema version exists
	var count int
	d.conn.QueryRow("SELECT COUNT(*) FROM schema_version").Scan(&count)
	if count == 0 {
		_, err := d.conn.Exec("INSERT INTO schema_version (version) VALUES (?)", schemaVersion)
		return err
	}
	return nil
}

// Categories

func (d *DB) GetCategories() ([]Category, error) {
	rows, err := d.conn.Query(`
		SELECT c.id, c.name, c.sort_order, COUNT(t.id) as tool_count
		FROM categories c
		LEFT JOIN tools t ON t.category_id = c.id
		GROUP BY c.id
		ORDER BY c.sort_order, c.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.SortOrder, &c.ToolCount); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

func (d *DB) GetOrCreateCategory(name string, sortOrder int) (int64, error) {
	var id int64
	err := d.conn.QueryRow("SELECT id FROM categories WHERE name = ?", name).Scan(&id)
	if err == nil {
		return id, nil
	}
	res, err := d.conn.Exec("INSERT INTO categories (name, sort_order) VALUES (?, ?)", name, sortOrder)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Tools

func (d *DB) GetAllTools() ([]Tool, error) {
	rows, err := d.conn.Query(`
		SELECT id, name, description, category_id, source
		FROM tools
		ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tools []Tool
	for rows.Next() {
		var t Tool
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CategoryID, &t.Source); err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}
	return tools, nil
}

func (d *DB) GetToolsByCategory(categoryID int64) ([]Tool, error) {
	rows, err := d.conn.Query(`
		SELECT id, name, description, category_id, source
		FROM tools WHERE category_id = ?
		ORDER BY access_count DESC, name COLLATE NOCASE`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tools []Tool
	for rows.Next() {
		var t Tool
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CategoryID, &t.Source); err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}
	return tools, nil
}

func (d *DB) GetToolByName(name string) (*Tool, error) {
	var t Tool
	err := d.conn.QueryRow(`
		SELECT id, name, description, category_id, github_url, tags, source
		FROM tools WHERE name = ?`, name).Scan(
		&t.ID, &t.Name, &t.Description, &t.CategoryID, &t.GithubURL, &t.Tags, &t.Source)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (d *DB) GetCommands(toolID int64) ([]Command, error) {
	rows, err := d.conn.Query(`
		SELECT id, tool_id, name, command, description, usage_example,
		       COALESCE(cmd_group, ''), COALESCE(safety_warning, '')
		FROM commands WHERE tool_id = ?
		ORDER BY name COLLATE NOCASE`, toolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cmds []Command
	for rows.Next() {
		var c Command
		if err := rows.Scan(&c.ID, &c.ToolID, &c.Name, &c.Cmd, &c.Description,
			&c.UsageExample, &c.CmdGroup, &c.SafetyWarning); err != nil {
			return nil, err
		}
		cmds = append(cmds, c)
	}
	return cmds, nil
}

func (d *DB) GetCommandCount(toolID int64) (int, error) {
	var count int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM commands WHERE tool_id = ?", toolID).Scan(&count)
	return count, err
}

// SaveAskResult saves a Claude Ask response to the library
func (d *DB) SaveAskResult(result AskResult, categoryID int64) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Check if tool already exists
	var existingID int64
	err = tx.QueryRow("SELECT id FROM tools WHERE name = ?", result.ToolName).Scan(&existingID)

	if err == sql.ErrNoRows {
		// New tool
		res, err := tx.Exec(`
			INSERT INTO tools (name, description, category_id, source)
			VALUES (?, ?, ?, 'claude-ask')`,
			result.ToolName, result.Description, categoryID)
		if err != nil {
			return err
		}
		existingID, _ = res.LastInsertId()
	} else if err != nil {
		return err
	}
	// else: tool exists, we'll add commands to it

	for _, cmd := range result.AnswerCommands {
		_, err := tx.Exec(`
			INSERT OR IGNORE INTO commands (tool_id, name, command, description)
			VALUES (?, ?, ?, ?)`,
			existingID, cmd.Name, strings.TrimSpace(cmd.Command), cmd.Description)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// InsertTool inserts a tool with its commands (used by starter seeding)
func (d *DB) InsertTool(t Tool, commands []Command) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO tools (name, description, category_id, github_url, tags, source, access_count)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.Name, t.Description, t.CategoryID, t.GithubURL, t.Tags, t.Source, t.AccessCount)
	if err != nil {
		return err
	}

	toolID, _ := res.LastInsertId()
	for _, c := range commands {
		_, err := tx.Exec(`
			INSERT INTO commands (tool_id, name, command, description, usage_example, cmd_group, safety_warning)
			VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''))`,
			toolID, c.Name, c.Cmd, c.Description, c.UsageExample, c.CmdGroup, c.SafetyWarning)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Search

func (d *DB) SearchTools(query string) ([]Tool, error) {
	var rows *sql.Rows
	var err error

	if len(query) < 3 {
		rows, err = d.conn.Query(`
			SELECT id, name, description, category_id, source
			FROM tools WHERE name LIKE ? || '%'
			ORDER BY access_count DESC, name`, query)
	} else {
		rows, err = d.conn.Query(`
			SELECT t.id, t.name, t.description, t.category_id, t.source
			FROM tools_fts
			JOIN tools t ON t.id = tools_fts.rowid
			WHERE tools_fts MATCH ? || '*'
			ORDER BY rank`, query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tools []Tool
	for rows.Next() {
		var t Tool
		if err := rows.Scan(&t.ID, &t.Name, &t.Description, &t.CategoryID, &t.Source); err != nil {
			return nil, err
		}
		tools = append(tools, t)
	}
	return tools, nil
}

// HasTools returns true if any tools exist in the database
func (d *DB) HasTools() bool {
	var count int
	d.conn.QueryRow("SELECT COUNT(*) FROM tools").Scan(&count)
	return count > 0
}

// GetAppState retrieves a value from the app_state table
func (d *DB) GetAppState(key string) string {
	var val string
	d.conn.QueryRow("SELECT value FROM app_state WHERE key = ?", key).Scan(&val)
	return val
}

// SetAppState sets a value in the app_state table
func (d *DB) SetAppState(key, value string) {
	d.conn.Exec(`INSERT INTO app_state (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
}
