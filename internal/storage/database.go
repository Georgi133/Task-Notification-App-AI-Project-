package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const (
	appDirName = "TaskNotifier"
	dbFileName = "tasks.db"
)

// InitDB opens (or creates) the SQLite database in the user's config directory
// and ensures the schema is up to date.
func InitDB() (*sql.DB, error) {
	dbPath, err := dbFilePath()
	if err != nil {
		return nil, fmt.Errorf("resolve db path: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return db, nil
}

// dbFilePath returns the full path to the database file, creating the
// parent directory if it does not exist.
func dbFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("get user config dir: %w", err)
	}

	dir := filepath.Join(configDir, appDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create app dir: %w", err)
	}

	return filepath.Join(dir, dbFileName), nil
}

// migrate creates the tasks table if it does not already exist.
func migrate(db *sql.DB) error {
	const query = `
		CREATE TABLE IF NOT EXISTS tasks (
			id             INTEGER PRIMARY KEY AUTOINCREMENT,
			name           TEXT    NOT NULL,
			execution_date TEXT    NOT NULL,
			status         TEXT    NOT NULL DEFAULT 'upcoming'
		);
	`
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("create tasks table: %w", err)
	}
	return nil
}
