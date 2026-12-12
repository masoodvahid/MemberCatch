// Package store holds the local SQLite database and its migrations.
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, no CGO needed
)

type Store struct {
	DB *sql.DB
}

// DefaultPath returns ~/Library/Application Support/MemberCatch/data.db on macOS.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "MemberCatch")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "data.db"), nil
}

func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: one writer; avoids SQLITE_BUSY between goroutines
	s := &Store{DB: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.DB.Close() }

// migrations are append-only. Never edit an applied entry; add a new one.
var migrations = []string{
	// 1: accounts, channels, posts
	`CREATE TABLE accounts (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		platform    TEXT NOT NULL CHECK (platform IN ('eitaa','bale')),
		name        TEXT NOT NULL,
		method      TEXT NOT NULL CHECK (method IN ('eitaayar','bale_bot')),
		secret_ref  TEXT NOT NULL,
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE channels (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		account_id  INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		title       TEXT NOT NULL,
		chat_id     TEXT NOT NULL,
		signature   TEXT NOT NULL DEFAULT '',
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE (account_id, chat_id)
	);
	CREATE TABLE posts (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		channel_id    INTEGER NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
		text          TEXT NOT NULL DEFAULT '',
		file_path     TEXT NOT NULL DEFAULT '',
		add_signature INTEGER NOT NULL DEFAULT 1,
		status        TEXT NOT NULL CHECK (status IN ('scheduled','sending','sent','failed')),
		scheduled_at  DATETIME NOT NULL,
		sent_at       DATETIME,
		error         TEXT NOT NULL DEFAULT '',
		created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX idx_posts_due ON posts(status, scheduled_at);
	CREATE INDEX idx_posts_channel ON posts(channel_id, created_at);`,
	// 2: settings, member count snapshots, public username for Eitaa web stats
	`CREATE TABLE settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
	CREATE TABLE member_snapshots (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		channel_id  INTEGER NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
		count       INTEGER NOT NULL,
		source      TEXT NOT NULL DEFAULT 'api',
		taken_at    DATETIME NOT NULL
	);
	CREATE INDEX idx_snap_channel_time ON member_snapshots(channel_id, taken_at);
	ALTER TABLE channels ADD COLUMN public_username TEXT NOT NULL DEFAULT '';`,
}

func (s *Store) migrate() error {
	if _, err := s.DB.Exec(`CREATE TABLE IF NOT EXISTS schema_version (version INTEGER NOT NULL)`); err != nil {
		return err
	}
	var v int
	if err := s.DB.QueryRow(`SELECT COALESCE(MAX(version),0) FROM schema_version`).Scan(&v); err != nil {
		return err
	}
	for i := v; i < len(migrations); i++ {
		tx, err := s.DB.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_version(version) VALUES (?)`, i+1); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
