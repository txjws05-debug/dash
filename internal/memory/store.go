package memory

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Store manages persistence of Memory entries in SQLite.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at the given path.
func Open(dbPath string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// Enable WAL mode for better concurrent reads.
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable WAL: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return &Store{db: db}, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// Set inserts or updates a memory entry. If the key exists with the same
// source and the value differs, the old value is recorded in the history
// table. If the key exists but value is unchanged, only updated_at is
// refreshed. Returns true if a new entry was created or an update occurred.
func (s *Store) Set(m Memory) (bool, error) {
	now := time.Now()
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	m.UpdatedAt = now

	existing, err := s.Get(m.Key)
	if err != nil {
		return false, err
	}

	if existing != nil {
		// Same source, same value: just refresh timestamp, no history.
		if existing.Value == m.Value {
			_, err := s.db.Exec(
				"UPDATE memories SET updated_at = ? WHERE key = ?",
				m.UpdatedAt.Format(time.RFC3339), m.Key,
			)
			return false, err
		}

		// Value changed: record history and update.
		if err := s.recordHistory(m.Key, existing.Value, m.Value); err != nil {
			return false, fmt.Errorf("record history: %w", err)
		}

		_, err := s.db.Exec(
			`UPDATE memories SET value = ?, type = ?, source = ?, source_line = ?,
			 confidence = ?, updated_at = ? WHERE key = ?`,
			m.Value, string(m.Type), m.Source, m.SourceLine,
			m.Confidence, m.UpdatedAt.Format(time.RFC3339), m.Key,
		)
		return true, err
	}

	// New entry.
	_, err = s.db.Exec(
		`INSERT INTO memories (key, value, type, source, source_line, confidence, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.Key, m.Value, string(m.Type), m.Source, m.SourceLine,
		m.Confidence, m.CreatedAt.Format(time.RFC3339), m.UpdatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return false, fmt.Errorf("insert: %w", err)
	}
	return true, nil
}

// Get retrieves a single memory by exact key. Returns nil if not found.
func (s *Store) Get(key string) (*Memory, error) {
	row := s.db.QueryRow(
		"SELECT key, value, type, source, source_line, confidence, created_at, updated_at FROM memories WHERE key = ?",
		key,
	)
	return scanMemory(row)
}

// Find searches for memories whose value or key contains the keyword (case-insensitive).
// If namespace is non-empty, only keys starting with that prefix are considered.
// Results are ordered by key.
func (s *Store) Find(keyword string, namespace string, limit int) ([]Memory, error) {
	var query strings.Builder
	var args []any

	query.WriteString("SELECT key, value, type, source, source_line, confidence, created_at, updated_at FROM memories WHERE 1=1")

	if namespace != "" {
		query.WriteString(" AND key LIKE ?")
		args = append(args, namespace+".%")
	}

	if keyword != "" {
		query.WriteString(" AND (value LIKE ? OR key LIKE ?)")
		pattern := "%" + keyword + "%"
		args = append(args, pattern, pattern)
	}

	query.WriteString(" ORDER BY key")

	if limit > 0 {
		query.WriteString(" LIMIT ?")
		args = append(args, limit)
	}

	rows, err := s.db.Query(query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}
	defer rows.Close()

	var results []Memory
	for rows.Next() {
		m, err := scanMemoryFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, *m)
	}
	return results, rows.Err()
}

// List returns all memory keys matching the given prefix pattern.
// Pattern can be a namespace (e.g. "alpha") or a full prefix ("alpha.project").
// If pattern is empty, returns all memories.
func (s *Store) List(pattern string) ([]Memory, error) {
	var query string
	var args []any

	if pattern == "" {
		query = "SELECT key, value, type, source, source_line, confidence, created_at, updated_at FROM memories ORDER BY key"
	} else {
		query = "SELECT key, value, type, source, source_line, confidence, created_at, updated_at FROM memories WHERE key LIKE ? ORDER BY key"
		args = append(args, pattern+".%")
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	defer rows.Close()

	var results []Memory
	for rows.Next() {
		m, err := scanMemoryFromRows(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, *m)
	}
	return results, rows.Err()
}

// ListNamespaces returns distinct namespace prefixes (first segment of keys).
func (s *Store) ListNamespaces() ([]string, error) {
	rows, err := s.db.Query("SELECT DISTINCT substr(key, 1, instr(key || '.', '.') - 1) AS ns FROM memories ORDER BY ns")
	if err != nil {
		return nil, fmt.Errorf("list namespaces: %w", err)
	}
	defer rows.Close()

	var namespaces []string
	for rows.Next() {
		var ns string
		if err := rows.Scan(&ns); err != nil {
			return nil, err
		}
		if ns != "" {
			namespaces = append(namespaces, ns)
		}
	}
	return namespaces, rows.Err()
}

// Delete removes a memory by key. Returns true if a row was deleted.
func (s *Store) Delete(key string) (bool, error) {
	result, err := s.db.Exec("DELETE FROM memories WHERE key = ?", key)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

// GetHistory returns all historical value changes for a given key.
func (s *Store) GetHistory(key string) ([]HistoryEntry, error) {
	rows, err := s.db.Query(
		"SELECT id, memory_key, old_value, new_value, changed_at FROM memory_history WHERE memory_key = ? ORDER BY changed_at DESC",
		key,
	)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var e HistoryEntry
		var changedAt string
		if err := rows.Scan(&e.ID, &e.MemoryKey, &e.OldValue, &e.NewValue, &changedAt); err != nil {
			return nil, err
		}
		e.ChangedAt, _ = time.Parse(time.RFC3339, changedAt)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (s *Store) recordHistory(key, oldValue, newValue string) error {
	_, err := s.db.Exec(
		"INSERT INTO memory_history (memory_key, old_value, new_value, changed_at) VALUES (?, ?, ?, ?)",
		key, oldValue, newValue, time.Now().Format(time.RFC3339),
	)
	return err
}

// migrate creates tables if they don't exist.
func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS memories (
		id INTEGER PRIMARY KEY,
		key TEXT NOT NULL UNIQUE,
		value TEXT NOT NULL,
		type TEXT NOT NULL DEFAULT 'fact',
		source TEXT,
		source_line INTEGER,
		confidence REAL NOT NULL DEFAULT 0.80,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS memory_history (
		id INTEGER PRIMARY KEY,
		memory_key TEXT NOT NULL,
		old_value TEXT,
		new_value TEXT NOT NULL,
		changed_at TEXT NOT NULL
	);
	`
	_, err := db.Exec(schema)
	return err
}

func scanMemory(row *sql.Row) (*Memory, error) {
	var m Memory
	var c, u string
	var srcLine sql.NullInt64
	var src sql.NullString

	err := row.Scan(&m.Key, &m.Value, &m.Type, &src, &srcLine, &m.Confidence, &c, &u)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	m.CreatedAt, _ = time.Parse(time.RFC3339, c)
	m.UpdatedAt, _ = time.Parse(time.RFC3339, u)
	if src.Valid {
		m.Source = src.String
	}
	if srcLine.Valid {
		m.SourceLine = int(srcLine.Int64)
	}
	return &m, nil
}

func scanMemoryFromRows(rows *sql.Rows) (*Memory, error) {
	var m Memory
	var c, u string
	var srcLine sql.NullInt64
	var src sql.NullString

	err := rows.Scan(&m.Key, &m.Value, &m.Type, &src, &srcLine, &m.Confidence, &c, &u)
	if err != nil {
		return nil, err
	}

	m.CreatedAt, _ = time.Parse(time.RFC3339, c)
	m.UpdatedAt, _ = time.Parse(time.RFC3339, u)
	if src.Valid {
		m.Source = src.String
	}
	if srcLine.Valid {
		m.SourceLine = int(srcLine.Int64)
	}
	return &m, nil
}
